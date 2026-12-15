# Laravel Go starter for CloudPloy

A minimal [Laravel Go](https://github.com/laravel/go) app (go.laravel.com v0.3.0) that deploys on [CloudPloy](https://cloudploy.com) with no settings.

## Deploy

[![Deploy to CloudPloy](https://cloudploy.com/button-cloud.svg)](https://cloudploy.com/deploy?repo=https%3A%2F%2Fgithub.com%2FCloudPloyHQ%2Fexample-laravel-go&target=cloud) [![Deploy to AWS via CloudPloy](https://cloudploy.com/button-aws.svg)](https://cloudploy.com/deploy?repo=https%3A%2F%2Fgithub.com%2FCloudPloyHQ%2Fexample-laravel-go&target=aws) [![Deploy to VPS via CloudPloy](https://cloudploy.com/button-vps.svg)](https://cloudploy.com/deploy?repo=https%3A%2F%2Fgithub.com%2FCloudPloyHQ%2Fexample-laravel-go&target=vps)

CloudPloy finds `go.mod`, builds the binary and serves it on port 8080. The app needs no database.

## What is in it

- `main.go`: starts the app with one route group and the `/up` health check.
- `routes/web.go`: `GET /` renders `resources/views/home.html`.
- `resources/views/home.html`: the home page.

On start the app listens on `0.0.0.0` and on `$PORT` (8080 if unset). If `APP_KEY` is not set it uses a temporary key, so set `APP_KEY` for sessions that survive a restart. It answers the hosts in `APP_URL`, `PRIMARY_DOMAIN` and `DEFAULT_SUBDOMAIN`, or any host when none of them is set. `SERVER_HOST`, `SERVER_PORT` and `APP_KEY` from the environment or `.env` always win.

## Run locally

You need Go 1.27 or later.

```shell
go run .
```

Open http://127.0.0.1:8080. The health check is at http://127.0.0.1:8080/up.

To build a binary:

```shell
go build -o app .
./app
```

## Use it as a template

1. Click **Use this template** on GitHub, or clone the repo and push it to your own.
2. Change the page in `resources/views/home.html` and add routes in `routes/web.go`.
3. Deploy your repo on CloudPloy.

When you need a database, sessions or queues, see the [Laravel Go docs](https://laravel.com/go/docs). The full app skeleton is at [laravel/go](https://github.com/laravel/go).

## License

MIT. See [LICENSE](LICENSE).
