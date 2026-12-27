package api

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/lejianwen/rustdesk-api/v2/global"
	"github.com/lejianwen/rustdesk-api/v2/service"
	"github.com/lejianwen/rustdesk-api/v2/utils"
)

// The login code doubles as the OAuth state, so whoever starts a login knows it. These cookies
// record which browser started a login, and which one completed the provider sign-in, so that a
// link sent to somebody else cannot sign the sender in as them.
const (
	oauthStartCookie = "oidc_start_"
	oauthBindCookie  = "oidc_bind_"
	oauthCookieAge   = 5 * 60
)

func setOauthCookie(c *gin.Context, name, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/api",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   strings.HasPrefix(strings.ToLower(global.Config.Rustdesk.ApiServer), "https://"),
		SameSite: http.SameSiteLaxMode,
	})
}

func oauthCookieMatches(c *gin.Context, name, want string) bool {
	if want == "" {
		return false
	}
	got, err := c.Cookie(name)
	return err == nil && subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

// RememberOauthBrowser ties a login to the browser that started it. Requests made by other sites
// get no cookie; such a login needs confirmation like one started by a RustDesk client.
func RememberOauthBrowser(c *gin.Context, state string, item *service.OauthCacheItem) {
	item.Ip = c.ClientIP()
	item.BrowserKey = utils.RandomString(32)
	if site := c.GetHeader("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
		return
	}
	setOauthCookie(c, oauthStartCookie+state, item.BrowserKey, oauthCookieAge)
}

// SameOauthBrowser reports whether this browser started the login.
func SameOauthBrowser(c *gin.Context, state string, item *service.OauthCacheItem) bool {
	return oauthCookieMatches(c, oauthStartCookie+state, item.BrowserKey)
}

func rememberOauthBindBrowser(c *gin.Context, state string, item *service.OauthCacheItem) {
	item.BindKey = utils.RandomString(32)
	setOauthCookie(c, oauthBindCookie+state, item.BindKey, oauthCookieAge)
}

// SameOauthBindBrowser reports whether this browser completed the provider sign-in.
func SameOauthBindBrowser(c *gin.Context, state string, item *service.OauthCacheItem) bool {
	return oauthCookieMatches(c, oauthBindCookie+state, item.BindKey)
}

func oauthFail(c *gin.Context, message string) {
	c.HTML(http.StatusOK, "oauth_fail.html", gin.H{"message": message})
}

func oauthConfirmPage(c *gin.Context, state string, item *service.OauthCacheItem, username string) {
	item.ConfirmKey = utils.RandomString(32)
	c.Header("Content-Security-Policy", "frame-ancestors 'none'")
	c.Header("X-Frame-Options", "DENY")
	c.Header("Cache-Control", "no-store")
	c.Header("Referrer-Policy", "no-referrer")
	c.HTML(http.StatusOK, "oauth_confirm.html", gin.H{
		"state":    state,
		"key":      item.ConfirmKey,
		"username": username,
		"device":   item.DeviceName,
		"id":       item.Id,
		"os":       item.DeviceOs,
		"ip":       item.Ip,
	})
}

// OauthConfirm completes a login that another device started, once the user has approved it.
// @Tags Oauth
// @Summary Approve a login started on another device
// @Accept  x-www-form-urlencoded
// @Produce  html
// @Router /oidc/confirm [post]
func (o *Oauth) OauthConfirm(c *gin.Context) {
	state := c.PostForm("state")
	oauthService := service.AllService.OauthService
	item := oauthService.GetOauthCache(state)
	if item == nil {
		oauthFail(c, "OauthExpired")
		return
	}
	// the key is only ever shown on the confirmation page, so the sender of a link cannot know it
	if item.ConfirmKey == "" || item.PendingUserId == 0 ||
		subtle.ConstantTimeCompare([]byte(c.PostForm("key")), []byte(item.ConfirmKey)) != 1 {
		oauthFail(c, "ParamsError")
		return
	}
	item.ConfirmKey = ""
	if c.PostForm("action") != "approve" {
		oauthService.DeleteOauthCache(state)
		oauthFail(c, "OauthDenied")
		return
	}
	item.UserId = item.PendingUserId
	c.HTML(http.StatusOK, "oauth_success.html", gin.H{"message": "OauthSuccess"})
}
