<div align="center" >
  <img src="assets/logo.svg" width="100px" alt="Astral logo" />
</div>

# Astral

a minimal digital content marketplace with powered by
1. Go - backend
2. pg - primary database
3. pgx - database driver
4. sqlc - generate type-safe code from SQL
5. goose - database migration tool
6. datastar - hybrid frontend framework
7. coder/websocket - web-socket library
8. scs - session pgx based
9. rustfs - s3 bucket
10. docker - containerization

# Steps to get started

```
bash
# 1. Clone the repository
git clone https://github.com/sumit-poudel/astral.git
# 2. Create .env
cp .env.example .env
# 3. Start the application
docker-compose up -d
# 4. Visit http://localhost:8080
```
# tree

```
.
├── assets
│   └── logo.svg
├── cmd
│   ├── cli
│   │   └── cli.go
│   ├── ml
│   │   └── main.go
│   └── web
│       ├── model
│       │   └── template.go
│       ├── context.go
│       ├── handler.go
│       ├── helper.go
│       ├── helper_test.go
│       ├── main.go
│       ├── messages.go
│       ├── middleware.go
│       └── routes.go
├── data
│   ├── migrations
│   │   ├── 20260917123431_astral.sql
│   │   ├── 20260922182517_session.sql
│   │   ├── 20261212115057_category.sql
│   │   ├── 20261215073632_profile.sql
│   │   └── 20261219034415_chat.sql
│   └── queries
│       ├── category.sql
│       ├── messages.sql
│       ├── product.sql
│       └── user.sql
├── internal
│   ├── bucket
│   │   └── s3.go
│   ├── db
│   │   ├── category.sql.go
│   │   ├── db.go
│   │   ├── messages.sql.go
│   │   ├── models.go
│   │   ├── product.sql.go
│   │   └── user.sql.go
│   ├── soc
│   │   ├── client.go
│   │   ├── event.go
│   │   └── hub.go
│   └── validator
│       ├── constant.go
│       └── validator.go
├── views
│   ├── static
│   │   ├── assets
│   │   │   └── logo.svg
│   │   ├── js
│   │   │   ├── datastar.js
│   │   │   ├── reconnecting-websocket.min.js
│   │   │   └── soc.js
│   │   ├── boiler.css
│   │   └── styles.css
│   ├── styles
│   │   └── index.css
│   ├── editProfile.templ
│   ├── editProfile_templ.go
│   ├── error.templ
│   ├── error_templ.go
│   ├── forbidden.templ
│   ├── forbidden_templ.go
│   ├── inbox.templ
│   ├── inbox_templ.go
│   ├── index.templ
│   ├── index_templ.go
│   ├── layout.templ
│   ├── layout_templ.go
│   ├── login.templ
│   ├── login_templ.go
│   ├── notfound.templ
│   ├── notfound_templ.go
│   ├── product.templ
│   ├── product_templ.go
│   ├── profile.templ
│   ├── profile_templ.go
│   ├── search.templ
│   ├── search_templ.go
│   ├── signup.templ
│   ├── signup_templ.go
│   ├── upload.templ
│   ├── upload_templ.go
│   └── views.go
├── .air.toml
├── .dockerignore
├── .env.example
├── .gitignore
├── datastar.js
├── docker-compose.yaml
├── Dockerfile
├── go.mod
├── go.sum
├── LICENSE
├── Makefile
├── package.json
├── README.md
└── sqlc.yaml
```
