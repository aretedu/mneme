package builtin

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/aretedu/mneme-cards/internal/content"
	"github.com/aretedu/mneme-cards/internal/plugins/domain"
)

const author = "mneme"

var forbiddenLatex = regexp.MustCompile(`\\(href|url|includegraphics|htmlClass|htmlId|htmlStyle|htmlData|html@|def|gdef|edef|xdef|newcommand|renewcommand|providecommand|let|futurelet|input|include|write|immediate|openout|csname)\b`)

var codeLanguages = []string{"plain", "go", "javascript", "typescript", "python", "java", "kotlin", "swift", "c", "cpp", "csharp", "rust", "php", "ruby", "sql", "bash", "json", "yaml", "xml", "css", "markdown"}

var codeLabels = []string{"текст", "Go", "JavaScript", "TypeScript", "Python", "Java", "Kotlin", "Swift", "C", "C++", "C#", "Rust", "PHP", "Ruby", "SQL", "Bash", "JSON", "YAML", "XML/HTML", "CSS", "Markdown"}

func Manifests() []domain.Manifest {
	return []domain.Manifest{math(), code(), cloze(), voice()}
}

func math() domain.Manifest {
	return domain.Manifest{
		ID:          "math",
		Version:     1,
		Name:        "Формула",
		Description: "Математична формула в записі LaTeX, як у підручнику. Можна вставити посеред речення або окремим рядком.",
		Author:      author,
		Builtin:     true,
		Placements:  []content.Placement{content.Inline, content.Block},
		Fields: []domain.Field{
			{Name: "latex", Type: domain.TypeText, Label: "формула (LaTeX)", Hint: `наприклад \frac{a}{b} або x^2 + y^2 = r^2`, Required: true, MaxLength: 2000, Widget: "latex"},
			{Name: "speak", Type: domain.TypeString, Label: "як прочитати вголос", Hint: "необов'язково: «ікс у квадраті»", MaxLength: 300},
		},
		Hooks: domain.Hooks{
			Check: func(p content.Params) error {
				if m := forbiddenLatex.FindString(domain.String(p, "latex")); m != "" {
					return fmt.Errorf("command %s is not allowed", m)
				}
				return nil
			},
			Plain:  func(p content.Params) string { return "$" + domain.String(p, "latex") + "$" },
			Spoken: func(p content.Params) string { return domain.String(p, "speak") },
		},
	}
}

func code() domain.Manifest {
	return domain.Manifest{
		ID:          "code",
		Version:     1,
		Name:        "Код",
		Description: "Фрагмент коду з підсвіткою синтаксису.",
		Author:      author,
		Builtin:     true,
		Placements:  []content.Placement{content.Block},
		Fields: []domain.Field{
			{Name: "language", Type: domain.TypeEnum, Label: "мова", Values: codeLanguages, Labels: codeLabels, Default: "plain"},
			{Name: "code", Type: domain.TypeText, Label: "код", Required: true, MaxLength: 4000, KeepSpaces: true, Widget: "code"},
		},
		Hooks: domain.Hooks{
			Plain:  func(p content.Params) string { return strings.TrimRight(domain.String(p, "code"), "\n") },
			Spoken: func(content.Params) string { return "" },
		},
	}
}

func cloze() domain.Manifest {
	return domain.Manifest{
		ID:          "cloze",
		Version:     1,
		Name:        "Пропуск",
		Description: "Слово або фраза, яку приховано під час повторення і відкрито після відповіді.",
		Author:      author,
		Builtin:     true,
		Placements:  []content.Placement{content.Inline},
		Fields: []domain.Field{
			{Name: "answer", Type: domain.TypeString, Label: "приховане", Required: true, MaxLength: 300},
			{Name: "hint", Type: domain.TypeString, Label: "підказка", Hint: "необов'язково, видно замість пропуску", MaxLength: 100},
		},
		Hooks: domain.Hooks{
			Plain:  func(p content.Params) string { return domain.String(p, "answer") },
			Spoken: func(p content.Params) string { return domain.String(p, "answer") },
		},
	}
}

func voice() domain.Manifest {
	return domain.Manifest{
		ID:          "voice",
		Version:     1,
		Name:        "Озвучка",
		Description: "Кнопка, що читає цю сторону картки вибраним голосом або персонажем.",
		Author:      author,
		Builtin:     true,
		Placements:  []content.Placement{content.Block},
		Fields: []domain.Field{
			{Name: "voice", Type: domain.TypeString, Label: "голос або персонаж", Hint: "порожньо — голос за мовою тексту", MaxLength: 80, Pattern: `^(voice:[a-z0-9-]{1,40}|character:[0-9a-f-]{36})$`, Widget: "voice"},
			{Name: "text", Type: domain.TypeText, Label: "що прочитати", Hint: "порожньо — текст сторони", MaxLength: 1000},
			{Name: "autoplay", Type: domain.TypeBoolean, Label: "грати одразу під час повторення", Default: false},
		},
		Hooks: domain.Hooks{
			Plain:  func(content.Params) string { return "" },
			Spoken: func(p content.Params) string { return domain.String(p, "text") },
			Voice:  func(p content.Params) string { return domain.String(p, "voice") },
		},
	}
}
