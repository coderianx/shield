package xss

var Patterns = []string{
	"<script",
	"</script>",
	"javascript:",
	"onerror=",
	"onload=",
	"onclick=",
	"onmouseover=",
}
