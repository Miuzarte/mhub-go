module github.com/Miuzarte/mhub-go

go 1.26.5

require (
	github.com/Miuzarte/mhub-logi v0.0.0-00010101000000-000000000000
	github.com/fsnotify/fsnotify v1.10.1
	github.com/rs/zerolog v1.35.1
	github.com/traefik/yaegi v0.16.1
)

require (
	github.com/Miuzarte/logi-hidpp v0.0.0-00010101000000-000000000000 // indirect
	github.com/mattn/go-colorable v0.1.14 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	golang.org/x/sys v0.47.0 // indirect
)

replace (
	github.com/Miuzarte/logi-hidpp => B:\Git\logi-hidpp
	github.com/Miuzarte/mhub-logi => B:\Git\mhub-logi
)
