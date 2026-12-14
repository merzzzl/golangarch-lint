package templater

var (
	EscapeMarkdownForTest = new(Service).runEscapeMarkdown
	FormatListForTest     = new(Service).runList
)
