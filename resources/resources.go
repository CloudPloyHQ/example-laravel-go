package resources

import (
	"embed"
	"io/fs"
)

//go:embed views
var files embed.FS

// Views holds the HTML templates in resources/views.
var Views, _ = fs.Sub(files, "views")
