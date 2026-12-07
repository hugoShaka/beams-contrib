package skills

import _ "embed"

// Embedded because the body is full of backticks, which raw strings cannot hold.
//
//go:embed codev/body.md
var codevBody string

var codev = Skill{
	Name:        "codev",
	Description: "Code, build, and test inside a remote codev server over Teleport SSH. Use for any coding task unless the user says otherwise.",
	Body:        codevBody,
}
