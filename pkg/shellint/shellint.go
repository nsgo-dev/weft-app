package shellint

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

const (
	EnvDisable = "WEFT_SHELL_INTEGRATION"
)

var (
	installOnce sync.Once
	installRoot string
	installErr  error
)

// Inject returns an updated command and environment that enables automatic
// Weft shell integration (OSC 133 semantic prompts + OSC 7 CWD reporting) for
// interactive zsh, bash, and fish shells without modifying user dotfiles.
//
// Set WEFT_SHELL_INTEGRATION=0 in env or process environment to opt out.
func Inject(command []string, env []string) ([]string, []string) {
	if runtime.GOOS == "windows" || runtime.GOOS == "js" || runtime.GOOS == "ios" || runtime.GOOS == "android" {
		return command, env
	}
	if isDisabled(env) {
		return command, env
	}

	// Only inject when launching an interactive default shell (no explicit script/flags).
	var shellPath string
	switch len(command) {
	case 0:
		shellPath = defaultShell()
	case 1:
		shellPath = strings.TrimSpace(command[0])
	default:
		return command, env
	}
	kind := detectShellKind(shellPath)
	if kind == "" {
		return command, env
	}

	root, err := ensureScripts()
	if err != nil || root == "" {
		return command, env
	}

	outEnv := append([]string(nil), env...)
	outEnv = setEnv(outEnv, "WEFT_SHELL_INTEGRATION", "1")

	switch kind {
	case "zsh":
		orig, hasOrig := lookupEnv(outEnv, "ZDOTDIR")
		if hasOrig {
			outEnv = setEnv(outEnv, "WEFT_ORIG_ZDOTDIR", orig)
			outEnv = setEnv(outEnv, "WEFT_HAS_ORIG_ZDOTDIR", "1")
		} else {
			outEnv = setEnv(outEnv, "WEFT_ORIG_ZDOTDIR", "")
			outEnv = setEnv(outEnv, "WEFT_HAS_ORIG_ZDOTDIR", "0")
		}
		outEnv = setEnv(outEnv, "ZDOTDIR", filepath.Join(root, "zsh"))
		return command, outEnv

	case "bash":
		rcFile := filepath.Join(root, "bash", "init.bash")
		return []string{shellPath, "--rcfile", rcFile, "-i"}, outEnv

	case "fish":
		fishData := filepath.Join(root, "fish-data")
		cur, _ := lookupEnv(outEnv, "XDG_DATA_DIRS")
		if cur == "" {
			cur = "/usr/local/share:/usr/share"
		}
		if !strings.Contains(cur, fishData) {
			outEnv = setEnv(outEnv, "XDG_DATA_DIRS", fishData+":"+cur)
		}
		return command, outEnv
	}

	return command, env
}

// ScriptsDir returns the materialized shell integration directory (creating it if needed).
func ScriptsDir() (string, error) {
	return ensureScripts()
}

func isDisabled(env []string) bool {
	if v, ok := lookupEnv(env, EnvDisable); ok {
		v = strings.TrimSpace(strings.ToLower(v))
		return v == "0" || v == "false" || v == "off" || v == "no"
	}
	return false
}

func defaultShell() string {
	if sh := strings.TrimSpace(os.Getenv("SHELL")); sh != "" {
		return sh
	}
	if runtime.GOOS == "darwin" {
		return "/bin/zsh"
	}
	return "/bin/sh"
}

func detectShellKind(shellPath string) string {
	base := strings.ToLower(filepath.Base(strings.TrimSpace(shellPath)))
	switch base {
	case "zsh", "-zsh":
		return "zsh"
	case "bash", "-bash":
		return "bash"
	case "fish", "-fish":
		return "fish"
	default:
		return ""
	}
}

func lookupEnv(env []string, key string) (string, bool) {
	prefix := key + "="
	for i := len(env) - 1; i >= 0; i-- {
		if strings.HasPrefix(env[i], prefix) {
			return env[i][len(prefix):], true
		}
	}
	if v, ok := os.LookupEnv(key); ok {
		return v, true
	}
	return "", false
}

func setEnv(env []string, key, val string) []string {
	prefix := key + "="
	out := make([]string, 0, len(env)+1)
	for _, entry := range env {
		if !strings.HasPrefix(entry, prefix) {
			out = append(out, entry)
		}
	}
	return append(out, prefix+val)
}

func ensureScripts() (string, error) {
	installOnce.Do(func() {
		uid := os.Getuid()
		dir := filepath.Join(os.TempDir(), fmt.Sprintf("weft-shellint-%d", uid))
		installErr = materializeScripts(dir)
		if installErr == nil {
			installRoot = dir
		}
	})
	return installRoot, installErr
}

func materializeScripts(root string) error {
	files := map[string]string{
		filepath.Join("zsh", ".zshenv"):                                   zshEnvScript,
		filepath.Join("zsh", ".zprofile"):                                 zshProfileScript,
		filepath.Join("zsh", ".zshrc"):                                    zshRCScript,
		filepath.Join("zsh", ".zlogin"):                                   zshLoginScript,
		filepath.Join("bash", "init.bash"):                                bashInitScript,
		filepath.Join("fish-data", "fish", "vendor_conf.d", "weft.fish"):  fishInitScript,
	}
	for rel, body := range files {
		full := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			return err
		}
		if existing, err := os.ReadFile(full); err == nil && string(existing) == body {
			continue
		}
		tmp := full + ".tmp"
		if err := os.WriteFile(tmp, []byte(body), 0o600); err != nil {
			return err
		}
		if err := os.Rename(tmp, full); err != nil {
			_ = os.Remove(tmp)
			return err
		}
	}
	return nil
}

const zshEnvScript = `# Weft zsh wrapper (.zshenv) — preserves user dotfiles without modifying them.
_weft_user_zdotdir="${HOME}"
if [[ "${WEFT_HAS_ORIG_ZDOTDIR:-0}" == "1" && -n "${WEFT_ORIG_ZDOTDIR:-}" ]]; then
  _weft_user_zdotdir="${WEFT_ORIG_ZDOTDIR}"
fi
if [[ -r "${_weft_user_zdotdir}/.zshenv" ]]; then
  builtin source "${_weft_user_zdotdir}/.zshenv"
fi
`

const zshProfileScript = `# Weft zsh wrapper (.zprofile)
_weft_user_zdotdir="${HOME}"
if [[ "${WEFT_HAS_ORIG_ZDOTDIR:-0}" == "1" && -n "${WEFT_ORIG_ZDOTDIR:-}" ]]; then
  _weft_user_zdotdir="${WEFT_ORIG_ZDOTDIR}"
fi
if [[ -r "${_weft_user_zdotdir}/.zprofile" ]]; then
  builtin source "${_weft_user_zdotdir}/.zprofile"
fi
`

const zshLoginScript = `# Weft zsh wrapper (.zlogin)
_weft_user_zdotdir="${HOME}"
if [[ "${WEFT_HAS_ORIG_ZDOTDIR:-0}" == "1" && -n "${WEFT_ORIG_ZDOTDIR:-}" ]]; then
  _weft_user_zdotdir="${WEFT_ORIG_ZDOTDIR}"
fi
if [[ -r "${_weft_user_zdotdir}/.zlogin" ]]; then
  builtin source "${_weft_user_zdotdir}/.zlogin"
fi
`

const zshRCScript = `# Weft zsh shell integration (.zshrc) — OSC 133 semantic prompts + OSC 7 CWD.
_weft_user_zdotdir="${HOME}"
if [[ "${WEFT_HAS_ORIG_ZDOTDIR:-0}" == "1" && -n "${WEFT_ORIG_ZDOTDIR:-}" ]]; then
  _weft_user_zdotdir="${WEFT_ORIG_ZDOTDIR}"
  export ZDOTDIR="${WEFT_ORIG_ZDOTDIR}"
else
  unset ZDOTDIR
fi
unset WEFT_ORIG_ZDOTDIR WEFT_HAS_ORIG_ZDOTDIR

if [[ -r "${_weft_user_zdotdir}/.zshrc" ]]; then
  builtin source "${_weft_user_zdotdir}/.zshrc"
fi
unset _weft_user_zdotdir

if [[ -z "${_WEFT_ZSH_INTEGRATED:-}" ]]; then
  _WEFT_ZSH_INTEGRATED=1
  _weft_cmd_started=0
  printf '\033]7502;pid=%s\007' "$$"

  _weft_urlencode_pwd() {
    local str="$PWD"
    local out="" i c hex
    local LC_ALL=C
    for (( i = 1; i <= ${#str}; i++ )); do
      c="${str[i]}"
      case "$c" in
        [a-zA-Z0-9.~_/-]) out+="$c" ;;
        *) printf -v hex '%%%02X' "'$c"; out+="$hex" ;;
      esac
    done
    printf '%s' "$out"
  }

  _weft_precmd() {
    local exit_code=$?
    if (( _weft_cmd_started )); then
      printf '\033]133;D;%d\007' "$exit_code"
      _weft_cmd_started=0
    fi
    printf '\033]7;file://%s%s\007' "${HOST:-localhost}" "$(_weft_urlencode_pwd)"
    printf '\033]133;A\007'
    if [[ "$PS1" != *$'\033]133;B\007'* ]]; then
      PS1="${PS1}%{"$'\033]133;B\007'"%}"
    fi
  }

  _weft_preexec() {
    _weft_cmd_started=1
    local cmd="${1//$'\n'/ }"
    printf '\033]133;C;cmdline=%s\007' "${cmd:0:512}"
  }

  autoload -Uz add-zsh-hook 2>/dev/null || true
  if typeset -f add-zsh-hook >/dev/null 2>&1; then
    add-zsh-hook precmd _weft_precmd
    add-zsh-hook preexec _weft_preexec
  else
    precmd_functions+=(_weft_precmd)
    preexec_functions+=(_weft_preexec)
  fi
fi
`

const bashInitScript = `# Weft bash shell integration — OSC 133 semantic prompts + OSC 7 CWD.
if [[ -r /etc/profile ]]; then
  source /etc/profile
fi
if [[ -r "${HOME}/.bash_profile" ]]; then
  source "${HOME}/.bash_profile"
elif [[ -r "${HOME}/.bashrc" ]]; then
  source "${HOME}/.bashrc"
fi

if [[ -z "${_WEFT_BASH_INTEGRATED:-}" ]]; then
  _WEFT_BASH_INTEGRATED=1
  _weft_in_cmd=0
  printf '\033]7502;pid=%s\007' "$$"

  _weft_bash_debug() {
    [[ -n "${COMP_LINE:-}" ]] && return
    case "${BASH_COMMAND:-}" in
      _weft_bash_prompt*) return ;;
    esac
    if [[ "$_weft_in_cmd" == "0" ]]; then
      _weft_in_cmd=1
      local cmd="${BASH_COMMAND//$'\n'/ }"
      printf '\033]133;C;cmdline=%s\007' "${cmd:0:512}"
    fi
  }

  _weft_bash_prompt() {
    local exit_code=$?
    if [[ "$_weft_in_cmd" == "1" ]]; then
      printf '\033]133;D;%d\007' "$exit_code"
      _weft_in_cmd=0
    fi
    printf '\033]7;file://%s%s\007' "${HOSTNAME:-localhost}" "${PWD// /%20}"
    printf '\033]133;A\007'
    if [[ "$PS1" != *$'\033]133;B\007'* ]]; then
      PS1="${PS1}\[\033]133;B\007\]"
    fi
  }

  trap '_weft_bash_debug' DEBUG
  if [[ -n "${PROMPT_COMMAND:-}" ]]; then
    PROMPT_COMMAND="_weft_bash_prompt; ${PROMPT_COMMAND}"
  else
    PROMPT_COMMAND="_weft_bash_prompt"
  fi
fi
`

const fishInitScript = `# Weft fish shell integration — OSC 133 semantic prompts + OSC 7 CWD.
if status is-interactive; and not set -q _WEFT_FISH_INTEGRATED
  set -g _WEFT_FISH_INTEGRATED 1
  printf '\033]7502;pid=%s\007' "$fish_pid"

  function _weft_fish_preexec --on-event fish_preexec
    set -l cmd (string replace -a \n ' ' -- "$argv[1]")
    printf '\033]133;C;cmdline=%s\007' (string sub -l 512 -- "$cmd")
  end

  function _weft_fish_postexec --on-event fish_postexec
    set -l st $status
    printf '\033]133;D;%d\007' $st
  end

  function _weft_fish_prompt --on-event fish_prompt
    set -l host (hostname 2>/dev/null; or echo localhost)
    printf '\033]7;file://%s%s\007' "$host" (string escape --style=url -- "$PWD")
    printf '\033]133;A\007'
  end
end
`
