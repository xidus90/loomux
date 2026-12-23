package detect

import "slices"

// A signal is a file that means something, plus what it means.
//
// Data rather than a chain of ifs: the table is what a reader of the spec
// compares against, and a new stack is a row instead of a branch.
type signal struct {
	// path is matched literally; glob is matched with path.Match, its last
	// segment alone, what stands before it literally. Exactly one of them is
	// set.
	path   string
	glob   string
	stacks []string
	// contains, when set, must appear in the file for the signal to count.
	// That is what separates a Godot project with C# from one without.
	contains string
	// besides, when set, must exist beside the match in the same area. The
	// spec's TypeScript row is a conjunction, not two rows: a tsconfig.json
	// without a package.json is a configuration file, not a project.
	besides string
	// owns, when set and matched in the root, makes the root the stack's
	// only area: a solution, a Cargo workspace or a CMake or Meson project
	// builds what lies below it, and a member checked on its own would build
	// it a second time, or in C++ find no build tree at all.
	owns bool
	// below, when set, holds extensions of which some file under the area
	// must carry one: a Gradle build in Kotlin DSL is a Java project only with
	// Java sources.
	below []string
	// nested, when set, ends that search at a directory holding its own
	// path: a member package is a project of its own.
	nested bool
	// joins, when set, names a stack whose ownership of the root takes this
	// signal's matches below the root in as well: an Android plugin applied
	// in app/ belongs to the root's Gradle build.
	joins string
}

var signals = []signal{
	{path: "pyproject.toml", stacks: []string{"python"}},
	{path: "pyproject.toml", contains: "[tool.pyright]", stacks: []string{"python", "pyright"}},
	{path: "pyrightconfig.json", stacks: []string{"python", "pyright"}},
	{path: "pyproject.toml", contains: "[tool.mypy]", stacks: []string{"python", "mypy"}},
	{path: "mypy.ini", stacks: []string{"python", "mypy"}},
	{path: ".mypy.ini", stacks: []string{"python", "mypy"}},
	{path: "setup.cfg", contains: "[mypy]", stacks: []string{"python", "mypy"}},
	{path: "uv.lock", stacks: []string{"python", "uv"}},
	{path: "requirements.txt", stacks: []string{"python"}},
	{path: "manage.py", stacks: []string{"python", "django"}},
	{path: "project.godot", stacks: []string{"godot", "gdscript"}},
	{path: "CMakeLists.txt", stacks: []string{"cpp", "cmake"}, owns: true},
	{path: "CMakePresets.json", stacks: []string{"cpp", "cmake"}, owns: true},
	{path: "meson.build", stacks: []string{"cpp", "meson"}, owns: true},
	{glob: "*.cpp", stacks: []string{"cpp"}},
	{glob: "*.hpp", stacks: []string{"cpp"}},
	{path: ".clang-tidy", stacks: []string{"cpp", "clang-tidy"}},
	{path: ".clang-format", stacks: []string{"cpp", "clang-format"}},
	{path: "tsconfig.json", besides: "package.json", stacks: []string{"typescript"}},
	// JavaScript shares every tool with TypeScript but tsc, which its lane
	// guards on a tsconfig.json.
	{path: "package.json", below: ecmaExts, nested: true, stacks: []string{"typescript"}},
	{path: "biome.json", stacks: []string{"biome", "typescript"}},
	// The quotes keep ts-jest and @types/jest out; a tooling package.json
	// with jest stays the question it is.
	{path: "package.json", contains: `"jest"`, stacks: []string{"jest"}},
	{glob: "jest.config.*", stacks: []string{"jest"}},
	{path: "pnpm-workspace.yaml", stacks: []string{"pnpm"}},
	{path: ".gdlintrc", stacks: []string{"gdlint", "gdscript"}},
	{path: "addons/gut/plugin.cfg", stacks: []string{"gut", "gdscript"}},
	{path: "docker-compose.yml", stacks: []string{"docker"}},
	{path: "compose.yaml", stacks: []string{"docker"}},
	{path: "pom.xml", stacks: []string{"java", "maven"}, owns: true},
	{path: "build.gradle", stacks: []string{"java", "gradle"}, owns: true},
	{path: "settings.gradle", stacks: []string{"java", "gradle"}, owns: true},
	{path: "build.gradle.kts", below: []string{".java"}, stacks: []string{"java", "gradle"}, owns: true},
	{path: "settings.gradle.kts", below: []string{".java"}, stacks: []string{"java", "gradle"}, owns: true},
	// The Android plugin's id, its buildscript classpath, or the version
	// catalog a plugins alias reads it from.
	{path: "build.gradle", contains: "com.android", stacks: []string{"android"}, joins: "gradle"},
	{path: "build.gradle.kts", contains: "com.android", stacks: []string{"android"}, joins: "gradle"},
	{path: "gradle/libs.versions.toml", contains: "com.android", stacks: []string{"android"}, joins: "gradle"},
	// Composer means PHP without a .php file yet. The root's vendor/ serves
	// its packages, which checked on their own would share it side by side.
	{path: "composer.json", stacks: []string{"php"}, owns: true},
	{path: "phpunit.xml", stacks: []string{"php"}},
	{path: "phpunit.xml.dist", stacks: []string{"php"}},
	{path: "phpunit.dist.xml", stacks: []string{"php"}},
	{glob: "*.sln", stacks: []string{"csharp"}, owns: true},
	{glob: "*.slnx", stacks: []string{"csharp"}, owns: true},
	{glob: "*.csproj", stacks: []string{"csharp"}},
	{path: "global.json", stacks: []string{"csharp"}},
	// The runner global.json chooses decides how dotnet test runs; the
	// properties and packages of a project do not.
	{path: "global.json", contains: "Microsoft.Testing.Platform", stacks: []string{"csharp", "mtp"}},
	{path: "Directory.Build.props", stacks: []string{"csharp"}},
	{path: "Cargo.toml", stacks: []string{"rust"}, owns: true},
	{path: "go.mod", stacks: []string{"go"}},
	{path: ".golangci.yml", stacks: []string{"go", "golangci-lint"}},
	{path: ".golangci.yaml", stacks: []string{"go", "golangci-lint"}},
	// Every place stylelint's configuration search looks (cosmiconfig's
	// defaults for the name stylelint) except package.json, which counts
	// only with a "stylelint" key.
	{path: ".stylelintrc", stacks: []string{"css", "stylelint"}},
	{path: ".stylelintrc.json", stacks: []string{"css", "stylelint"}},
	{path: ".stylelintrc.yaml", stacks: []string{"css", "stylelint"}},
	{path: ".stylelintrc.yml", stacks: []string{"css", "stylelint"}},
	{path: ".stylelintrc.js", stacks: []string{"css", "stylelint"}},
	{path: ".stylelintrc.ts", stacks: []string{"css", "stylelint"}},
	{path: ".stylelintrc.cjs", stacks: []string{"css", "stylelint"}},
	{path: ".stylelintrc.mjs", stacks: []string{"css", "stylelint"}},
	{path: ".config/stylelintrc", stacks: []string{"css", "stylelint"}},
	{path: ".config/stylelintrc.json", stacks: []string{"css", "stylelint"}},
	{path: ".config/stylelintrc.yaml", stacks: []string{"css", "stylelint"}},
	{path: ".config/stylelintrc.yml", stacks: []string{"css", "stylelint"}},
	{path: ".config/stylelintrc.js", stacks: []string{"css", "stylelint"}},
	{path: ".config/stylelintrc.ts", stacks: []string{"css", "stylelint"}},
	{path: ".config/stylelintrc.cjs", stacks: []string{"css", "stylelint"}},
	{path: ".config/stylelintrc.mjs", stacks: []string{"css", "stylelint"}},
	{path: "stylelint.config.js", stacks: []string{"css", "stylelint"}},
	{path: "stylelint.config.ts", stacks: []string{"css", "stylelint"}},
	{path: "stylelint.config.cjs", stacks: []string{"css", "stylelint"}},
	{path: "stylelint.config.mjs", stacks: []string{"css", "stylelint"}},
	{glob: "*.css", stacks: []string{"css"}},
	{glob: "*.scss", stacks: []string{"css"}},
	// html-validate lints every area; .htmlhintrc keeps htmlhint in its own.
	{path: ".htmlhintrc", stacks: []string{"html", "htmlhint"}},
	{path: ".htmlvalidate.json", stacks: []string{"html"}},
	{path: ".htmlvalidate.js", stacks: []string{"html"}},
	{path: ".htmlvalidate.cjs", stacks: []string{"html"}},
	{path: ".htmlvalidate.mjs", stacks: []string{"html"}},
	{glob: "*.html", stacks: []string{"html"}},
	{glob: "*.htm", stacks: []string{"html"}},
	{path: "vue.config.js", stacks: []string{"vue", "typescript"}},
	// A component lies in src/, a directory of the package and no project of
	// its own, so the package.json is the signal and not the .vue file.
	{path: "package.json", contains: `"vue"`, below: []string{".vue"}, nested: true, stacks: []string{"vue"}},
	{path: "package.json", contains: `"nuxt"`, below: []string{".vue"}, nested: true, stacks: []string{"vue"}},
	{path: "package.json", contains: `"vue-tsc"`, stacks: []string{"vue-tsc"}},
	{path: "tsconfig.app.json", besides: "tsconfig.json", stacks: []string{"tsconfig-app"}},
	{path: "svelte.config.js", stacks: []string{"svelte", "typescript"}},
	// By the project and not by a component's directory: src/App.svelte would
	// make src an area beside its project's.
	{path: "package.json", below: []string{".svelte"}, nested: true, stacks: []string{"svelte"}},
	{path: "astro.config.mjs", stacks: []string{"astro", "typescript"}},
	// A script in the root makes the root the only area: its lint takes in
	// every script below. A suite in test/ or tests/ does as well, since it
	// is run from the root by convention.
	{path: ".shellcheckrc", stacks: []string{"shell", "shellcheck"}, owns: true},
	{glob: "*.sh", stacks: []string{"shell"}, owns: true},
	{glob: "*.bash", stacks: []string{"shell"}, owns: true},
	{glob: "*.bats", stacks: []string{"shell"}, owns: true},
	{glob: "test/*.bats", stacks: []string{"shell"}, owns: true},
	{glob: "tests/*.bats", stacks: []string{"shell"}, owns: true},
	// Every file sqlfluff reads its configuration from. It checks the whole
	// tree below the root and lets a nested configuration refine it, so a
	// directory linted on its own would be linted twice.
	{path: ".sqlfluff", stacks: []string{"sql", "sqlfluff"}, owns: true},
	{path: "pyproject.toml", contains: "[tool.sqlfluff", stacks: []string{"sql", "sqlfluff"}, owns: true},
	{path: "setup.cfg", contains: "[sqlfluff", stacks: []string{"sql", "sqlfluff"}, owns: true},
	{path: "tox.ini", contains: "[sqlfluff", stacks: []string{"sql", "sqlfluff"}, owns: true},
	{path: "pep8.ini", contains: "[sqlfluff", stacks: []string{"sql", "sqlfluff"}, owns: true},
	{glob: "*.sql", stacks: []string{"sql"}},
}

// An ambiguity is a finding that must not be decided here.
//
// The rule it serves is the spec's: what means the same everywhere is built
// in, what is project-dependent is asked. A false alarm costs more than a
// missing rule, so these leave the table as a question for the interview
// rather than as a stack.
type ambiguity struct {
	path string
	// unless names the file that resolves the question. A package.json is
	// only in doubt while no tsconfig.json stands beside it.
	unless string
	// unlessBelow resolves it as well, by a file with one of these extensions
	// under the area: a package.json above sources is their project.
	unlessBelow []string
	// unlessWorkspace resolves it in the root once the root declares
	// workspace members: their package.json files are the projects.
	unlessWorkspace bool
	note            string
}

var ambiguities = []ambiguity{
	{
		path: "manage.py",
		note: "django: migrations may be generated or hand-written -- protect `migrations/[0-9][0-9][0-9][0-9]_*.py`?",
	},
	{
		path:            "package.json",
		unless:          "tsconfig.json",
		unlessBelow:     slices.Concat(ecmaExts, []string{".vue", ".svelte"}),
		unlessWorkspace: true,
		note:            "package.json without tsconfig.json: a JavaScript project, or tooling for another language?",
	},
}

// ecmaExts are the extensions the code graph reads as JavaScript and
// TypeScript.
var ecmaExts = []string{".js", ".mjs", ".cjs", ".jsx", ".ts", ".mts", ".cts", ".tsx"}

// The wiki question, kept beside the others although its shape differs: a
// directory rather than a file, and answered by a marker inside it.
const wikiNote = "wiki/ without an OKF marker in index.md: a brain bundle, or a plain docs folder?"

// SignalNames lists every stack name a signal can report; the presets of
// verify select their variants by these names and are checked against them.
func SignalNames() []string {
	set := map[string]bool{}
	for _, sig := range signals {
		for _, s := range sig.stacks {
			set[s] = true
		}
	}
	return sorted(set)
}
