package project

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"lightkeeper/internal/model"
)

type Project struct {
	Name       string  `json:"name"`
	Path       string  `json:"path"`
	Hidden     bool    `json:"hidden"`
	Pinned     bool    `json:"pinned"`
	Discovered bool    `json:"discovered"`
	Branch     string  `json:"branch"`
	Git        *Status `json:"git,omitempty"`
	Ports      []int   `json:"ports"`
	Processes  int     `json:"processes"`
	RSS        *uint64 `json:"rssBytes"`
}

func (p Project) Memory() string {
	if p.RSS == nil {
		return "—"
	}
	return fmt.Sprintf("%d MiB", *p.RSS>>20)
}
func (p Project) PortList() string {
	if len(p.Ports) == 0 {
		return "Idle"
	}
	list := make([]string, len(p.Ports))
	for i, v := range p.Ports {
		list[i] = ":" + strconv.Itoa(v)
	}
	return strings.Join(list, " ")
}

func Root(t model.Target) string {
	if t.Root != nil {
		return *t.Root
	}
	if t.Protected == nil && t.CWD != nil && *t.CWD != "/" {
		return *t.CWD
	}
	return ""
}

type Workspace struct {
	Projects []Project `json:"projects"`
	Search
	Automatic     bool     `json:"automatic"`
	Hidden        []string `json:"hidden"`
	HiddenFolders []string `json:"hiddenFolders"`
}

// The native client needs the hidden paths as well as the rows so listeners
// arriving on its live subscription cannot bypass the visibility preference.
func LoadWorkspace(ctx context.Context, s model.Snapshot, dir string, fullGit, showHidden bool) (Workspace, error) {
	w := Workspace{Search: Search{Folders: []string{}, Exclusions: []string{}}, Hidden: []string{}, HiddenFolders: []string{}}
	if s.Source == "demo" {
		w.Projects = w.collectProjects(ctx, s, nil, nil, false, false)
		return w, nil
	}
	pinned, err := Pins(dir)
	if err != nil {
		return w, err
	}
	w.Search, w.Automatic, err = searchSettings(dir)
	if err != nil {
		return w, err
	}
	paths, err := hidden.read(dir)
	if err != nil {
		return w, err
	}
	w.Hidden = append(w.Hidden, paths...)
	w.HiddenFolders, err = HiddenFolders(dir)
	if err != nil {
		return w, err
	}
	roots, err := w.Search.roots(ctx, dir, false)
	if err != nil {
		return w, err
	}
	w.Projects = w.collectProjects(ctx, s, pinned, branches(ctx, roots), fullGit, showHidden)
	return w, nil
}

// Summarize once per process, even when it owns several listener rows.
func (w Workspace) summarize(s model.Snapshot, pins []string, found map[string]string) []Project {
	buckets := map[string]*Project{}
	get := func(root string) *Project {
		if buckets[root] == nil {
			buckets[root] = &Project{Name: filepath.Base(root), Path: root, Ports: []int{}}
		}
		return buckets[root]
	}
	for path, branch := range found {
		p := get(path)
		p.Discovered = true
		p.Branch = branch
	}
	for _, path := range pins {
		get(path).Pinned = true
	}
	for _, t := range s.Targets {
		root := Root(t)
		if root == "" {
			continue
		}
		p := get(root)
		if t.Branch != nil {
			p.Branch = *t.Branch
		}
		p.Processes++
		p.Ports = append(p.Ports, t.Ports()...)
		if t.RSS != nil {
			if p.RSS == nil {
				p.RSS = new(uint64)
			}
			*p.RSS += *t.RSS
		}
	}
	for _, path := range w.Hidden {
		if p := buckets[path]; p != nil {
			p.Hidden = true
		}
	}
	result := make([]Project, 0, len(buckets))
	for _, p := range buckets {
		p.Hidden = p.Hidden || HiddenByFolder(p.Path, w.HiddenFolders) != ""
		slices.Sort(p.Ports)
		p.Ports = slices.Compact(p.Ports)
		result = append(result, *p)
	}
	slices.SortFunc(result, func(a, b Project) int {
		if a.Pinned != b.Pinned {
			if a.Pinned {
				return -1
			}
			return 1
		}
		if !a.Pinned && (a.Processes > 0) != (b.Processes > 0) {
			if a.Processes > 0 {
				return -1
			}
			return 1
		}
		if n := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); n != 0 {
			return n
		}
		return strings.Compare(a.Path, b.Path)
	})
	return result
}

// WithListeners refreshes a visible terminal list without any file I/O or Git
// commands. Preserve status only while the branch is unchanged.
func (w Workspace) WithListeners(s model.Snapshot) []Project {
	found := map[string]string{}
	var pins []string
	previous := make(map[string]Project, len(w.Projects))
	for _, p := range w.Projects {
		if p.Discovered {
			found[p.Path] = p.Branch
		}
		if p.Pinned {
			pins = append(pins, p.Path)
		}
		previous[p.Path] = p
	}
	items := w.summarize(s, pins, found)
	for i := range items {
		p := &items[i]
		old := previous[p.Path]
		if p.Branch == "" && p.Pinned {
			p.Branch = old.Branch
		}
		if old.Branch == p.Branch {
			p.Git = old.Git
		} else if p.Branch != "" {
			p.Git = &Status{Pending: true}
		}
	}
	return items
}

func (w Workspace) collectProjects(ctx context.Context, s model.Snapshot, pins []string, found map[string]string, fullGit, showHidden bool) []Project {
	result := w.summarize(s, pins, found)
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	for i := range result {
		p := &result[i]
		if s.Source == "demo" {
			if p.Branch != "" {
				p.Git = &Status{Upstream: "origin/" + p.Branch,
					Latest: &Commit{"a82f31c", "Improve project discovery", "Dev", s.At.Add(-2 * time.Hour).Unix()}}
				if strings.EqualFold(p.Name, "snowshift") {
					p.Git.LastEdit = new(s.At.Add(-12 * time.Minute).Unix())
					p.Git.Changed = 3
					p.Git.Modified = 2
					p.Git.Untracked = 1
					p.Git.Ahead = 2
				}
				if strings.EqualFold(p.Name, "gridlock") {
					p.Git.Behind = 4
				}
			}
			continue
		}
		// Idle worktrees need only a bounded HEAD read for Projects.
		// Reserve full working tree checks for an explicit Git request.
		if p.Hidden && !showHidden {
			if p.Branch != "" || p.Pinned {
				p.Git = &Status{Pending: true}
			}
			continue
		}
		if p.Discovered && !p.Pinned && p.Processes == 0 && !fullGit {
			p.Git = &Status{Pending: true}
			continue
		}
		if p.Branch == "" && !p.Pinned {
			continue
		}
		if dir, branch := Resolve(p.Path); dir != p.Path {
			p.Git = &Status{Error: "Worktree unavailable"}
			continue
		} else {
			p.Branch = branch
		}
		status, branch := inspectGit(ctx, p.Path)
		if branch != "" {
			p.Branch = branch
		}
		p.Git = &status
	}
	return result
}

// Return the most specific rule. A sibling such as "team-old" must not match
// "team", and removing a parent rule must preserve any nested rules.
func HiddenByFolder(path string, folders []string) string {
	var match string
	for _, folder := range folders {
		if len(folder) > len(match) && (path == folder || strings.HasPrefix(path, folder+"/")) {
			match = folder
		}
	}
	return match
}
