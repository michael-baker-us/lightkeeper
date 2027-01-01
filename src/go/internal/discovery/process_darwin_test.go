package discovery

import (
	"testing"

	"lightkeeper/internal/model"
)

func TestListenerOwner(t *testing.T) {
	const python = "/opt/homebrew/Python.framework/Resources/Python.app/Contents/MacOS/Python"
	root := model.Ptr("/dev/website")
	dir := model.Ptr("/dev/website/public")
	protected := model.Ptr("shared")
	for _, tc := range []struct {
		name   string
		target model.Target
		exe    string
		want   string
	}{
		{"bundled server in worktree", model.Target{Executable: "Python", Root: root, CWD: dir}, python, "website"},
		{"bundled server outside Git", model.Target{Executable: "Python", CWD: dir}, python, "public"},
		{"desktop app", model.Target{Executable: "Code Helper", Root: root, CWD: dir, Protected: protected}, "/Applications/Visual Studio Code.app/Contents/Helpers/Code Helper", "Visual Studio Code"},
		{"protected process", model.Target{Executable: "postgres", CWD: dir, Protected: protected}, "/bin/postgres", "postgres"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, _ := listenerIdentity(tc.target, tc.exe); got != tc.want {
				t.Fatalf("owner = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestApplicationIdentityUsesOutermostProtectedBundle(t *testing.T) {
	const app = "/Applications/Visual Studio Code.app/Contents/"
	target := model.Target{Protected: model.Ptr("shared"), Root: model.Ptr("/dev/site")}
	name, plugin := listenerIdentity(target, app+"Frameworks/Code Helper (Plugin).app/Contents/MacOS/Code Helper (Plugin)")
	_, helper := listenerIdentity(target, app+"Frameworks/Code Helper.app/Contents/MacOS/Code Helper")
	_, copyID := listenerIdentity(target, "/other"+app+"MacOS/Electron")
	_, plain := listenerIdentity(target, "/usr/bin/service")
	target.Protected = nil
	_, runtime := listenerIdentity(target, "/opt/Python.app/Contents/MacOS/Python")
	if name != "Visual Studio Code" || plugin == "" || plugin != helper || plugin == copyID || plain != "" || runtime != "" {
		t.Fatal(name, plugin, helper, copyID, plain, runtime)
	}
}
