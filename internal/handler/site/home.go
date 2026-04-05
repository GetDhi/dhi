package site

import (
	"fmt"
	"html"
	"net/http"

	"dhi/internal/config"
)

func Home(cfg config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)

		_, _ = fmt.Fprintf(w, `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>%s</title>
  <style>
    :root { color-scheme: light; }
    body {
      margin: 0;
      font-family: Georgia, "Times New Roman", serif;
      background: linear-gradient(135deg, #f6f3ea 0%%, #e4efe8 100%%);
      color: #1f2a1f;
    }
    main {
      max-width: 56rem;
      margin: 0 auto;
      padding: 5rem 1.5rem;
    }
    .card {
      background: rgba(255, 255, 255, 0.88);
      border: 1px solid rgba(31, 42, 31, 0.12);
      border-radius: 1.25rem;
      padding: 2rem;
      box-shadow: 0 18px 40px rgba(31, 42, 31, 0.08);
    }
    h1 {
      margin-top: 0;
      font-size: clamp(2.2rem, 6vw, 4rem);
      line-height: 1;
    }
    p {
      font-size: 1.05rem;
      line-height: 1.7;
      max-width: 42rem;
    }
    code {
      background: rgba(31, 42, 31, 0.08);
      border-radius: 0.35rem;
      padding: 0.15rem 0.4rem;
    }
  </style>
</head>
<body>
  <main>
    <section class="card">
      <h1>Dhi is running.</h1>
      <p>Dhi is live with the core foundation in place. The Go server, configuration loader, migration runner, public site, and admin workspace are wired together and ready for real content operations.</p>
      <p>Try <code>/health</code> for a JSON health check and <code>/admin/</code> to open the admin workspace.</p>
      <p>Environment: <strong>%s</strong></p>
    </section>
  </main>
</body>
</html>`, html.EscapeString(cfg.App.Name), html.EscapeString(cfg.App.Environment))
	}
}
