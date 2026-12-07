package skills

import (
	"fmt"
	"os"
	"path/filepath"
)

type Skill struct {
	Name        string
	Description string
	Body        string
	// Files are keyed by their path relative to the skill directory.
	Files map[string]File
}

type File struct {
	Content    []byte
	Executable bool
}

var skills = []Skill{
	testTctl,
	testHelm,
	codev,
}

func Output() map[string]Skill {
	out := make(map[string]Skill, len(skills))
	for _, skill := range skills {
		out[skill.Name] = skill
	}
	return out
}

// Write writes the skill in dir/<name>, replacing any existing one so stale files do not linger.
func (s Skill) Write(dir string) error {
	root := filepath.Join(dir, s.Name)
	if err := os.RemoveAll(root); err != nil {
		return err
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	md := fmt.Sprintf("---\nname: %s\ndescription: %s\n---\n%s", s.Name, s.Description, s.Body)
	if err := os.WriteFile(filepath.Join(root, "SKILL.md"), []byte(md), 0o644); err != nil {
		return err
	}
	for name, f := range s.Files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if f.Executable {
			mode = 0o755
		}
		if err := os.WriteFile(path, f.Content, mode); err != nil {
			return err
		}
	}
	return nil
}
