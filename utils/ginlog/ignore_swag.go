package ginlog

func init() {
	Ignore("/swagger/doc.json")
	Ignore("/swagger/favicon-32x32.png")
	Ignore("/swagger/favicon-16x16.png")
	Ignore("/swagger/index.html")
	Ignore("/swagger/swagger-ui.css")
	Ignore("/swagger/swagger-ui.css.map")
	Ignore("/swagger/swagger-ui-bundle.js")
	Ignore("/swagger/swagger-ui-bundle.js.map")
	Ignore("/swagger/swagger-ui-standalone-preset.js")
	Ignore("/swagger/swagger-ui-standalone-preset.js.map")
}
