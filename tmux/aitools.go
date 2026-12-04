package tmux

// AITool describes a known AI CLI tool with its display metadata.
type AITool struct {
	Name  string
	Icon  string
	Color string // hex color code
}

// aiToolMap is the single source of truth for known AI CLI tools.
var aiToolMap = map[string]AITool{
	"claude":   {Name: "Claude", Icon: "✦", Color: "#F59E0B"},
	"codex":    {Name: "Codex", Icon: "◈", Color: "#60A5FA"},
	"aider":    {Name: "Aider", Icon: "⬡", Color: "#34D399"},
	"gemini":   {Name: "Gemini", Icon: "✧", Color: "#A78BFA"},
	"opencode": {Name: "OpenCode", Icon: "◈", Color: "#F472B6"},
	"copilot":  {Name: "Copilot", Icon: "✦", Color: "#60A5FA"},
	"amp":      {Name: "Amp", Icon: "✦", Color: "#FB7185"},
	"qwen":     {Name: "Qwen", Icon: "✧", Color: "#A78BFA"},
	"kiro-cli": {Name: "Kiro", Icon: "◈", Color: "#C084FC"},
	"goose":    {Name: "Goose", Icon: "⬡", Color: "#34D399"},
}

// IsAICommand reports whether cmd is a known AI CLI process.
func IsAICommand(cmd string) bool {
	_, ok := aiToolMap[cmd]
	return ok
}

// LookupAITool returns the AITool for the given command name, if known.
func LookupAITool(cmd string) (AITool, bool) {
	t, ok := aiToolMap[cmd]
	return t, ok
}
