package mw

import "strconv"

// Redact hides a token: the log gets stars, whatever the token was.
func Redact(tok string) string {
	return "***"
}

// Log writes the access line and the size of the response after the inner layers have answered.
func Log(out Out) Middleware {
	return func(next Handler) Handler {
		return func(c *Ctx, r Req) Resp {
			resp := next(c, r)
			user := c.Get("user")
			tok := c.Get("tok")
			out.Log(r.Path + " " + strconv.Itoa(resp.Status) + " " + user + " " + Redact(tok))
			out.Metric(len(resp.Text))
			return resp
		}
	}
}

// Auth lets the request through when check accepts its token; else it answers 401 itself and the inner layers never see the request.
func Auth(check func(tok string) bool, out Out) Middleware {
	return func(next Handler) Handler {
		return func(c *Ctx, r Req) Resp {
			if !check(r.Token) {
				out.Err("unauthorized: " + r.Token + " from " + r.Header)
				return Resp{Status: 401, Text: "denied"}
			}
			c.Set("user", r.Header)
			c.Set("tok", r.Token)
			return next(c, r)
		}
	}
}

// Limit refuses the request when the client has used its quota, and else adds what is left to the text of the response.
func Limit(used, max int) Middleware {
	return func(next Handler) Handler {
		return func(c *Ctx, r Req) Resp {
			if used+1 > max {
				return Resp{Status: 429, Text: "slow down " + strconv.Itoa(used)}
			}
			resp := next(c, r)
			resp.Text += " left=" + strconv.Itoa(max-used)
			return resp
		}
	}
}
