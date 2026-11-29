package banner

const art = `    _                      _       __
   (_)___ ___  ____  _____(_)___  / /_
  / / __ ` + "`" + `__ \/ __ \/ ___/ / __ \/ __/
 / / / / / / / /_/ / /  / / / / / /_
/_/_/ /_/ /_/ .___/_/  /_/_/ /_/\__/
           /_/`

const tagline = "github.com/fecailabs"

func Render(version string, color bool) string {
	if color {
		return "\n\x1b[36;1m" + art + "\x1b[0m  \x1b[90mv" + version + "\x1b[0m\n\n\t\t\x1b[90m" + tagline + "\x1b[0m\n"
	}
	return "\n" + art + "  v" + version + "\n\n\t\t" + tagline + "\n"
}
