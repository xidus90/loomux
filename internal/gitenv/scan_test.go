package gitenv_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func repoRoot() string {
	_, here, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(here), "..", "..")
}

// gitCall reports whether expr starts git: exec.Command("git", ...) or
// exec.CommandContext(ctx, "git", ...).
func gitCall(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return false
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	if pkg, ok := selector.X.(*ast.Ident); !ok || pkg.Name != "exec" {
		return false
	}
	index := 0
	switch selector.Sel.Name {
	case "Command":
	case "CommandContext":
		index = 1
	default:
		return false
	}
	if len(call.Args) <= index {
		return false
	}
	literal, ok := call.Args[index].(*ast.BasicLit)
	if !ok || literal.Kind != token.STRING {
		return false
	}
	value, err := strconv.Unquote(literal.Value)
	return err == nil && value == "git"
}

// protectors are what gives git an environment that also turns off the programs
// the repository names. Clean alone does not, so it counts in tests only.
var protectors = []string{"Environ", "ForCompare", "WithoutHooks"}

// scrubbing reports whether expr calls one of protectors, or Clean in a test
// -- directly, or through a variable assigned from one in body.
func scrubbing(expr ast.Expr, body *ast.BlockStmt, accepted []string, seen map[string]bool) bool {
	found := false
	ast.Inspect(expr, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.CallExpr:
			// Bare inside this package, qualified everywhere else.
			if name, ok := n.Fun.(*ast.Ident); ok && slices.Contains(accepted, name.Name) {
				found = true
			}
			if selector, ok := n.Fun.(*ast.SelectorExpr); ok && slices.Contains(accepted, selector.Sel.Name) {
				if pkg, ok := selector.X.(*ast.Ident); ok && pkg.Name == "gitenv" {
					found = true
				}
			}
		case *ast.Ident:
			if !seen[n.Name] && assignedScrubbing(n.Name, body, accepted, seen) {
				found = true
			}
		}
		return !found
	})
	return found
}

func assignedScrubbing(name string, body *ast.BlockStmt, accepted []string, seen map[string]bool) bool {
	seen[name] = true
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		assign, ok := node.(*ast.AssignStmt)
		if !ok || found {
			return !found
		}
		for i, lhs := range assign.Lhs {
			target, ok := lhs.(*ast.Ident)
			if ok && target.Name == name && i < len(assign.Rhs) && scrubbing(assign.Rhs[i], body, accepted, seen) {
				found = true
			}
		}
		return !found
	})
	return found
}

// envScrubbed reports whether one of the statements that follow a
// `name := exec.Command("git", ...)` sets name.Env from a scrubbed
// environment before name is assigned again.
func envScrubbed(following []ast.Stmt, name string, body *ast.BlockStmt, accepted []string) bool {
	for _, stmt := range following {
		assign, ok := stmt.(*ast.AssignStmt)
		if !ok {
			continue
		}
		for i, lhs := range assign.Lhs {
			switch target := lhs.(type) {
			case *ast.SelectorExpr:
				owner, ok := target.X.(*ast.Ident)
				if ok && owner.Name == name && target.Sel.Name == "Env" && i < len(assign.Rhs) {
					return scrubbing(assign.Rhs[i], body, accepted, map[string]bool{})
				}
			case *ast.Ident:
				if target.Name == name {
					return false
				}
			}
		}
	}
	return false
}

func unscrubbedInFunction(fset *token.FileSet, root string, body *ast.BlockStmt, accepted []string) []string {
	protected := map[ast.Expr]bool{}
	ast.Inspect(body, func(node ast.Node) bool {
		block, ok := node.(*ast.BlockStmt)
		if !ok {
			return true
		}
		for i, stmt := range block.List {
			assign, ok := stmt.(*ast.AssignStmt)
			if !ok || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 || !gitCall(assign.Rhs[0]) {
				continue
			}
			if name, ok := assign.Lhs[0].(*ast.Ident); ok && envScrubbed(block.List[i+1:], name.Name, body, accepted) {
				protected[assign.Rhs[0]] = true
			}
		}
		return true
	})

	var offenders []string
	ast.Inspect(body, func(node ast.Node) bool {
		if expr, ok := node.(ast.Expr); ok && gitCall(expr) && !protected[expr] {
			position := fset.Position(expr.Pos())
			relative, _ := filepath.Rel(root, position.Filename)
			offenders = append(offenders, fmt.Sprintf("%s:%d", filepath.ToSlash(relative), position.Line))
		}
		return true
	})
	return offenders
}

// unprotectedSpecs are the child.Spec literals in body that start git without
// a protected environment.
func unprotectedSpecs(fset *token.FileSet, path string, body *ast.BlockStmt) []string {
	var offenders []string
	ast.Inspect(body, func(node ast.Node) bool {
		spec, ok := node.(*ast.CompositeLit)
		if !ok {
			return true
		}
		fields := map[string]ast.Expr{}
		for _, element := range spec.Elts {
			if pair, ok := element.(*ast.KeyValueExpr); ok {
				if key, ok := pair.Key.(*ast.Ident); ok {
					fields[key.Name] = pair.Value
				}
			}
		}
		argv, ok := fields["Argv"].(*ast.CompositeLit)
		if !ok || len(argv.Elts) == 0 {
			return true
		}
		program, ok := argv.Elts[0].(*ast.BasicLit)
		if !ok || program.Value != `"git"` {
			return true
		}
		if env := fields["Env"]; env == nil || !scrubbing(env, body, protectors, map[string]bool{}) {
			offenders = append(offenders, fmt.Sprintf("%s:%d", path, fset.Position(spec.Pos()).Line))
		}
		return true
	})
	return offenders
}

// child.Run strips the environment itself, but switches no program off. A
// call whose argv arrives from elsewhere escapes this; check commit-msg
// --calibrate has its own test beside the hostile repository.
func TestNoGitChildRunsUnprotected(t *testing.T) {
	known := "internal/gitwork/remote.go" // asks origin the way the repository says
	var offenders []string
	seen := false
	eachFunction(t, func(fset *token.FileSet, _, path string, function *ast.FuncDecl) {
		found := unprotectedSpecs(fset, path, function.Body)
		if path == known {
			seen = seen || len(found) > 0
			return
		}
		offenders = append(offenders, found...)
	})
	if len(offenders) > 0 {
		t.Errorf("git runs unprotected at:\n%s", strings.Join(offenders, "\n"))
	}
	if !seen {
		t.Error("the scan no longer sees the call in " + known)
	}
}

// eachFunction calls visit for every function of this module's Go files.
func eachFunction(t *testing.T, visit func(fset *token.FileSet, root, path string, function *ast.FuncDecl)) {
	t.Helper()
	root := repoRoot()
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if path != root && (strings.HasPrefix(entry.Name(), ".") || entry.Name() == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		relative, _ := filepath.Rel(root, path)
		for _, decl := range file.Decls {
			if function, ok := decl.(*ast.FuncDecl); ok && function.Body != nil {
				visit(fset, root, filepath.ToSlash(relative), function)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Read off the source rather than trusted to review, as
// tests/test_git_env.py does for the Python suite: an inherited environment
// is invisible at the call site, and it costs the real repository's index,
// config or branch when it comes back.
func TestNoGitCallRunsWithAnInheritedEnvironment(t *testing.T) {
	var offenders []string
	eachFunction(t, func(fset *token.FileSet, root, path string, function *ast.FuncDecl) {
		accepted := protectors
		if strings.HasSuffix(path, "_test.go") {
			accepted = append([]string{"Clean"}, protectors...)
		}
		offenders = append(offenders, unscrubbedInFunction(fset, root, function.Body, accepted)...)
	})
	if len(offenders) > 0 {
		t.Fatalf("git runs with an inherited or unprotected environment at:\n%s", strings.Join(offenders, "\n"))
	}
}

// compares reports whether args name a git call that compares the working
// tree: status or diff with a flag, and no --cached.
func compares(args []ast.Expr) bool {
	var words []string
	for _, arg := range args {
		if literal, ok := arg.(*ast.BasicLit); ok && literal.Kind == token.STRING {
			word, _ := strconv.Unquote(literal.Value)
			words = append(words, word)
		}
	}
	if len(words) > 0 && words[0] == "git" {
		words = words[1:]
	}
	return len(words) > 1 && (words[0] == "status" || words[0] == "diff") &&
		strings.HasPrefix(words[1], "-") && !slices.Contains(words, "--cached")
}

// Environ leaves the content filters on, because a writing call needs them;
// only the caller knows that a call compares, so forgetting ForCompare is the
// mistake this finds. A call assembled some other way escapes it.
func TestEveryComparisonOfTheWorkingTreeGoesThroughForCompare(t *testing.T) {
	known := map[string]string{
		"internal/brain/vcs/vcs.go ChangedPaths":   "two commits, no working tree",
		"internal/compat/matrix.go ChangedSince":   "two commits, no working tree",
		"internal/cases/gitworld.go WriteGitAfter": "a world loomux built itself",
	}
	found := 0
	eachFunction(t, func(fset *token.FileSet, _, path string, function *ast.FuncDecl) {
		if strings.HasSuffix(path, "_test.go") {
			return
		}
		compared, protected := token.NoPos, false
		ast.Inspect(function.Body, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.CallExpr:
				if compares(n.Args) {
					compared = n.Pos()
				}
			case *ast.CompositeLit:
				if compares(n.Elts) {
					compared = n.Pos()
				}
			case *ast.SelectorExpr:
				protected = protected || n.Sel.Name == "ForCompare"
			}
			return true
		})
		if compared == token.NoPos {
			return
		}
		found++
		if _, ok := known[path+" "+function.Name.Name]; !ok && !protected {
			t.Errorf("%s:%d %s compares the working tree without gitenv.ForCompare", path, fset.Position(compared).Line, function.Name.Name)
		}
	})
	if found <= len(known) {
		t.Errorf("only %d comparing calls found: the scan no longer sees them", found)
	}
}
