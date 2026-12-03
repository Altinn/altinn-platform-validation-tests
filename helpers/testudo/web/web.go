// Package web is the web page that testudo serve shows at /: a form for the
// find endpoints, in plain HTML, JavaScript and CSS. It has no build step, so
// the files here are what the browser gets.
package web

import "embed"

// Files are the files of the web page, served as they are.
//
//go:embed index.html app.js style.css
var Files embed.FS
