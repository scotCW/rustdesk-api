package middleware

import "github.com/gin-gonic/gin"

// enforcedPolicy covers what is safe for every setup: no framing by other sites (clickjacking),
// no plugins and no <base> rewriting.
const enforcedPolicy = "frame-ancestors 'self'; object-src 'none'; base-uri 'self'"

// reportedPolicy is the full policy, only reported in the browser console for now. connect-src
// stays open to any host because relays and API servers are configured at run time, and
// 'unsafe-eval' is needed by protobufjs, which generates its decoders.
const reportedPolicy = "default-src 'self'; script-src 'self' 'unsafe-eval'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob:; font-src 'self' data:; media-src 'self' blob:; worker-src 'self' blob:; " +
	"connect-src 'self' http: https: ws: wss:; form-action 'self'; " + enforcedPolicy

// PageHeaders sets security headers on the admin UI and web client pages.
func PageHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Content-Security-Policy", enforcedPolicy)
		c.Header("Content-Security-Policy-Report-Only", reportedPolicy)
		c.Header("X-Content-Type-Options", "nosniff")
		// The web client checks the referrer to recognise links from the admin UI (same origin).
		c.Header("Referrer-Policy", "same-origin")
		c.Next()
	}
}
