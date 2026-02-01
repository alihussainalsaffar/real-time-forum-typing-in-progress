// FILE: .\internal\http\errorHandler\page_template.go
// PURPOSE: Page Template.

package errorHandler

import (
	"fmt"
	"strings"
)

const errorPageTemplate = `<!DOCTYPE html><html lang="en"><head><meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0"><title>{{TITLE}}</title><style>
:root{--bg-color:#121212;--text-color:#e0e0e0;--accent-color:#ff9800;--muted-color:#a0a0a0}
body{background:var(--bg-color);color:var(--text-color);font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,Helvetica,Arial,sans-serif;display:flex;justify-content:center;align-items:center;height:100vh;margin:0;text-align:center}
.container{padding:2rem;max-width:600px}
h1{font-size:4rem;margin:0;color:var(--accent-color)}
h2{font-size:2rem;margin:1rem 0}
p{color:var(--muted-color);font-size:1.2rem}
.btn{display:inline-block;margin-top:2rem;padding:.8rem 1.5rem;background:var(--accent-color);color:#000;text-decoration:none;font-weight:700;border-radius:4px;transition:opacity .2s}
.btn:hover{opacity:.9}
</style></head><body><div class="container"><h1>{{CODE}}</h1><h2>{{HEADING}}</h2><p>{{MESSAGE}}</p><a href="/" class="btn">Try Again</a></div></body></html>`

// buildErrorPage fills the HTML template with status code, heading, and message.
func buildErrorPage(status int, heading, message string) string {
	title := fmt.Sprintf("%d %s", status, heading)
	replacer := strings.NewReplacer(
		"{{TITLE}}", title,
		"{{CODE}}", fmt.Sprintf("%d", status),
		"{{HEADING}}", heading,
		"{{MESSAGE}}", message,
	)
	return replacer.Replace(errorPageTemplate)
}

