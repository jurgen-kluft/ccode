package clay

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/jurgen-kluft/ccode/clay/toolchain"
	corepkg "github.com/jurgen-kluft/go-core"
	"github.com/jurgen-kluft/go-ide/denv"
)

const (
	BuildInfoFilenameWithoutExt = "buildinfo"
)

type AppConfig struct {
	ProjectName string `json:"project,omitempty"`
	TargetOs    string `json:"os,omitempty"`
	TargetArch  string `json:"arch,omitempty"`
	TargetBuild string `json:"build,omitempty"`
	TargetBoard string `json:"board,omitempty"`
}

func (c *AppConfig) Equal(other *AppConfig) bool {
	return c.ProjectName == other.ProjectName &&
		c.TargetOs == other.TargetOs &&
		c.TargetArch == other.TargetArch &&
		c.TargetBuild == other.TargetBuild &&
		c.TargetBoard == other.TargetBoard
}

type App struct {
	Pkg         *denv.Package
	PkgVars     *corepkg.Vars
	Config      *AppConfig
	BuildTarget denv.BuildTarget
	BuildConfig denv.BuildConfig
}

func NewApp(pkg *denv.Package) *App {
	return &App{Pkg: pkg, Config: &AppConfig{}}
}

func GetBuildDirname(buildConfig denv.BuildConfig, buildTarget denv.BuildTarget) string {
	return buildTarget.Os().String() + "-" + buildTarget.Arch().String() + "-" + buildConfig.String()
}

func (a *App) GetBuildPath(subdir string) string {
	var buildPath string
	if len(a.Config.TargetBoard) > 0 {
		buildPath = filepath.Join("build", subdir, a.Config.TargetBoard)
	} else {
		buildPath = filepath.Join("build", subdir)
	}
	return buildPath
}

func GetNativeOs() string {
	switch runtime.GOOS {
	case "windows":
		return "windows"
	case "darwin":
		return "darwin"
	case "linux":
		return "linux"
	default:
		return runtime.GOOS
	}
}

func GetNativeArch() string {
	switch runtime.GOARCH {
	case "386":
		return "x86"
	case "amd64":
		return "x64"
	case "arm64":
		return "arm64"
	case "arm":
		return "arm32"
	case "riscv64":
		return "riscv64"
	default:
		return runtime.GOARCH
	}
}

func BuildTargetFromString(s string) denv.BuildTarget {
	return denv.BuildTargetFromString(s)
}

func ClayAppMain(pkg *denv.Package) int {
	executablePath, executableErr := os.Executable()
	if executableErr != nil {
		executablePath = os.Args[0]
	}
	return RunClayApp(pkg, os.Args[1:], os.Stdout, os.Stderr, executablePath)
}

func RunClayApp(pkg *denv.Package, args []string, stdout io.Writer, stderr io.Writer, executablePath string) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "Error: missing command; run 'clay help' for usage")
		return 1
	}

	command := args[0]
	commandArgs := args[1:]
	if command == "help" || command == "-h" || command == "--help" {
		if len(commandArgs) > 0 {
			fmt.Fprintf(stderr, "Error: %s does not accept arguments\n", command)
			return 1
		}
		helpPath := filepath.Join(filepath.Dir(executablePath), "clay-help.md")
		help, err := os.ReadFile(helpPath)
		if err != nil {
			fmt.Fprintf(stderr, "Error: unable to read help file %s: %v\n", helpPath, err)
			return 1
		}
		if _, err := stdout.Write(help); err != nil {
			fmt.Fprintf(stderr, "Error: unable to write help: %v\n", err)
			return 1
		}
		return 0
	}

	app := NewApp(pkg)

	// Parse command line arguments
	var err error
	switch command {
	case "generate":
		err = app.Generate(commandArgs)
	case "build":
		err = ParseProjectNameAndConfig(app, commandArgs)
		if err == nil && !app.Build() {
			err = fmt.Errorf("build failed")
		}
	case "build-info":
		if err = ParseProjectNameAndConfig(app, commandArgs); err == nil {
			err = app.BuildInfo()
		}
	case "clean":
		if err = ParseProjectNameAndConfig(app, commandArgs); err == nil {
			err = app.Clean()
		}
	case "flash":
		if err = ParseProjectNameAndConfig(app, commandArgs); err == nil {
			err = app.Flash()
		}
	case "monitor":
		var port string
		var baud int
		if port, baud, err = ParsePortAndBaud(commandArgs); err == nil {
			err = app.SerialMonitor(port, baud)
		}
	case "list-libraries":
		if err = rejectCommandArgs(command, commandArgs); err == nil {
			err = app.ListLibraries()
		}
	case "identify":
		if err = rejectCommandArgs(command, commandArgs); err == nil {
			app.Config.TargetArch = "esp32"
			var info *BoardInfo
			info, err = app.IdentifyBoard()
			if err == nil {
				info.Print()
			}
		}
	case "list-boards":
		var arch, board string
		var max int
		if arch, board, max, err = ParseArchBoardNameAndMax(commandArgs); err == nil {
			err = app.ListBoards(arch, board, max)
		}
	case "list-flash-sizes":
		var arch, board string
		if arch, board, err = ParseArchAndBoardName(commandArgs); err == nil {
			err = app.ListFlashSizes(arch, board)
		}
	case "board-info":
		var arch, board string
		var max int
		if arch, board, max, err = ParseArchBoardNameAndMax(commandArgs); err == nil {
			err = app.PrintBoardInfo(arch, board, max)
		}
	case "version":
		if err = rejectCommandArgs(command, commandArgs); err == nil {
			version := corepkg.NewVersionInfo()
			corepkg.LogInff("Version: %s", version.Version)
		}
	default:
		fmt.Fprintf(stderr, "Error: unknown command %q; run 'clay help' for usage\n", command)
		return 1
	}

	if err != nil {
		fmt.Fprintf(stderr, "Error: %v\n", err)
		return 1
	}
	return 0
}

func rejectCommandArgs(command string, args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("%s does not accept argument %q", command, args[0])
	}
	return nil
}

func ParseProjectNameAndConfig(app *App, args []string) error {
	flags := flag.NewFlagSet("clay", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&app.Config.ProjectName, "p", "", "Name of the project")
	flags.StringVar(&app.Config.TargetOs, "os", "", "Target OS (windows, darwin, linux, arduino)")
	flags.StringVar(&app.Config.TargetBuild, "build", "", "Format 'build' or 'build-variant', e.g. debug, debug-dev-none, release-dev-none, debug-dev-test)")
	flags.StringVar(&app.Config.TargetArch, "arch", "", "Cpu Architecture (amd64, x64, arm64, esp32, esp8266)")
	flags.StringVar(&app.Config.TargetBoard, "board", "", "Board name (s3, c3, xiao-c3, ...)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}

	app.Config.TargetArch = strings.ToLower(app.Config.TargetArch)
	app.Config.TargetOs = strings.ToLower(app.Config.TargetOs)
	app.Config.TargetBuild = strings.ToLower(app.Config.TargetBuild)
	app.Config.TargetBoard = strings.ToLower(app.Config.TargetBoard)

	configFilePath := "clay.json"
	loadedConfig := &AppConfig{}
	{
		if corepkg.FileExists(configFilePath) {
			data, err := os.ReadFile(configFilePath)
			if err != nil {
				return fmt.Errorf("failed to read config file %s: %w", configFilePath, err)
			}
			err = json.Unmarshal(data, &loadedConfig)
			if err != nil {
				return fmt.Errorf("failed to parse config file %s: %w", configFilePath, err)
			}
		}
	}

	if len(app.Config.ProjectName) == 0 {
		app.Config.ProjectName = loadedConfig.ProjectName
	} else if app.Config.ProjectName == "all" {
		app.Config.ProjectName = "*"
	}

	if len(app.Config.TargetBoard) > 0 {
		app.Config.TargetOs = "arduino"
		if len(app.Config.TargetArch) != 0 && app.Config.TargetArch != "esp32" && app.Config.TargetArch != "esp8266" {
			app.Config.TargetArch = "esp32"
		}
	}

	if len(app.Config.TargetOs) == 0 {
		app.Config.TargetOs = loadedConfig.TargetOs
	} else {
		// If the target OS was specified on the command line, clear the board and arch
		switch app.Config.TargetOs {
		case "native":
			app.Config.TargetBoard = ""
			app.Config.TargetArch = GetNativeArch()
			app.Config.TargetOs = GetNativeOs()
		case "windows":
			app.Config.TargetBoard = ""
			app.Config.TargetArch = "x64"
		case "darwin":
			app.Config.TargetBoard = ""
			app.Config.TargetArch = GetNativeArch()
		case "linux":
			app.Config.TargetBoard = ""
			app.Config.TargetArch = "amd64"
		case "arduino":
			if len(app.Config.TargetArch) == 0 {
				app.Config.TargetArch = "esp32"
			}
		}
	}
	if len(app.Config.TargetOs) == 0 {
		switch runtime.GOOS {
		case "windows":
			app.Config.TargetOs = "windows"
		case "darwin":
			app.Config.TargetOs = "darwin"
		default:
			app.Config.TargetOs = "linux"
		}
	}

	if app.Config.TargetOs == "arduino" {
		if len(app.Config.TargetBoard) == 0 {
			app.Config.TargetBoard = loadedConfig.TargetBoard
		}
		if len(app.Config.TargetBoard) == 0 {
			switch app.Config.TargetArch {
			case "esp32":
				app.Config.TargetBoard = "esp32"
			case "esp8266":
				app.Config.TargetBoard = "generic"
			}
		}
	}

	if len(app.Config.TargetBuild) == 0 {
		app.Config.TargetBuild = loadedConfig.TargetBuild
	}
	if len(app.Config.TargetBuild) == 0 {
		app.Config.TargetBuild = "debug-dev-test"
	}

	if len(app.Config.TargetArch) == 0 {
		app.Config.TargetArch = loadedConfig.TargetArch
	}
	if len(app.Config.TargetArch) == 0 {
		app.Config.TargetArch = runtime.GOARCH
		switch app.Config.TargetOs {
		case "arduino":
			app.Config.TargetArch = "esp32"
		case "darwin":
			app.Config.TargetArch = "arm64"
		case "windows":
			app.Config.TargetArch = "x64"
		case "linux":
			app.Config.TargetArch = "amd64"
		}
	}

	// If any of the config values were updated from the command line flags, write back the config file
	// Compare the loaded and current config, when they are different we need to update the file
	if app.Config.Equal(loadedConfig) == false {
		jsonContent, err := json.MarshalIndent(app.Config, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal config file %s: %w", configFilePath, err)
		}
		if err := os.WriteFile(configFilePath, jsonContent, 0644); err != nil {
			return fmt.Errorf("failed to write config file %s: %w", configFilePath, err)
		}
	}

	corepkg.LogInfof("Project: %s", app.Config.ProjectName)
	corepkg.LogInfof("Os: %s", app.Config.TargetOs)
	corepkg.LogInfof("Arch: %s", app.Config.TargetArch)
	corepkg.LogInfof("Build: %s", app.Config.TargetBuild)
	if len(app.Config.TargetBoard) > 0 {
		corepkg.LogInfof("Board: %s", app.Config.TargetBoard)
	}

	app.BuildConfig = denv.BuildConfigFromString(app.Config.TargetBuild)
	buildTargetStr := fmt.Sprintf("%s(%s)", app.Config.TargetOs, app.Config.TargetArch)
	app.BuildTarget = denv.BuildTargetFromString(buildTargetStr)
	return nil
}

func (a *App) Build() (success bool) {
	// Create the build directory
	buildPath := a.GetBuildPath(GetBuildDirname(a.BuildConfig, a.BuildTarget))
	os.MkdirAll(buildPath+"/", os.ModePerm)

	prjs, err := a.CreateProjects(a.BuildTarget, a.BuildConfig)
	if err != nil {
		corepkg.LogError(err, "Failed to create projects")
		return false
	}

	for _, prj := range prjs {
		a.SetToolchain(prj, buildPath)
	}

	var numberOfProjects int
	var numberOfNoMatchConfigs int
	var outOfDate int

	// First build libraries
	for _, prj := range prjs {
		if prj.DevProject.BuildType.IsLibrary() && prj.CanBuildFor(a.BuildConfig, a.BuildTarget) {
			numberOfProjects++
			if buildOutOfDate, buildError := prj.Build(a.BuildConfig, a.BuildTarget, buildPath); buildError {
				return false
			} else {
				outOfDate += buildOutOfDate
			}
		} else {
			numberOfNoMatchConfigs++
		}
	}

	// If we have a project name, we should reduce the list of executable projects to only that one
	filteredProjects := []*Project{}
	if a.Config.ProjectName != "*" && a.Config.ProjectName != "" {
		projectNames := []string{}
		projectMap := map[string]*Project{}
		for _, prj := range prjs {
			if prj.IsExecutable() && prj.CanBuildFor(a.BuildConfig, a.BuildTarget) {
				projectNames = append(projectNames, prj.DevProject.Name)
				projectMap[prj.DevProject.Name] = prj
			}
		}

		cm := corepkg.NewClosestMatch(projectNames, []int{2})
		closest := cm.ClosestN(a.Config.ProjectName, 1)
		for _, prjName := range closest {
			filteredProjects = append(filteredProjects, projectMap[prjName])
		}
	} else {
		for _, prj := range prjs {
			if prj.IsExecutable() && prj.CanBuildFor(a.BuildConfig, a.BuildTarget) {
				filteredProjects = append(filteredProjects, prj)
			}
		}
	}

	// Then build applications
	for _, prj := range filteredProjects {
		numberOfProjects++
		if buildOutOfDate, buildErr := prj.Build(a.BuildConfig, a.BuildTarget, buildPath); buildErr {
			return false
		} else {
			outOfDate += buildOutOfDate
		}
	}

	if outOfDate == 0 && numberOfProjects > 0 {
		corepkg.LogInfo("Nothing to build, everything is up to date")
	} else if numberOfProjects == 0 {
		corepkg.LogError(fmt.Errorf("!"), "No matching project configurations found")
	}

	return true
}

func (a *App) Clean() error {
	buildPath := a.GetBuildPath(GetBuildDirname(a.BuildConfig, a.BuildTarget))
	prjs, err := a.CreateProjects(a.BuildTarget, a.BuildConfig)
	if err != nil {
		return err
	}

	for _, prj := range prjs {
		for _, cfg := range prj.Config {
			if cfg.BuildConfig.Contains(a.BuildConfig) {
				fmt.Println(prj.DevProject.Name, a.BuildConfig.String())

				projectBuildPath := prj.GetBuildPath(buildPath)
				corepkg.LogInfo("Clean " + projectBuildPath)

				if err := os.RemoveAll(projectBuildPath + "/"); err != nil {
					return corepkg.LogError(err, "Failed to remove build directory")
				}

				if err := os.MkdirAll(projectBuildPath+"/", os.ModePerm); err != nil {
					return corepkg.LogError(err, "Failed to create build directory")
				}
			}
		}
	}

	return nil
}

func (a *App) ListLibraries() error {
	prjs, err := a.CreateProjects(a.BuildTarget, a.BuildConfig)
	if err != nil {
		return err
	}

	configs := make([]string, 0, 16)
	nameToIndex := make(map[string]int)
	for _, prj := range prjs {
		if idx, ok := nameToIndex[prj.DevProject.Name]; !ok {
			idx = len(configs)
			nameToIndex[prj.DevProject.Name] = idx
			configs = append(configs, a.BuildConfig.String())
		} else {
			configs[idx] += ", " + a.BuildConfig.String()
		}
	}

	for _, prj := range prjs {
		if i, ok := nameToIndex[prj.DevProject.Name]; ok {
			corepkg.LogInfo("Project: %s", prj.DevProject.Name)
			corepkg.LogInfo("  Configs: %s", configs[i])
			if len(prj.Dependencies) > 0 {
				corepkg.LogInfo("  Libraries:")
				for _, dep := range prj.Dependencies {
					corepkg.LogInfo("  - %s", dep.DevProject.Name)
				}
			}
			corepkg.LogInfo()

			// Remove the entry from the map to avoid duplicates
			delete(nameToIndex, prj.DevProject.Name)
		}
	}

	return nil
}

// CreateProjects creates projects using the package.json file, it will create
// projects that match the build target and build configuration.
func (a *App) CreateProjects(buildTarget denv.BuildTarget, buildConfig denv.BuildConfig) ([]*Project, error) {
	projects := make([]*Project, 0, 4)

	// First create the projects without dependencies
	projectNameToIndex := make(map[string]int)

	for _, devPrj := range a.Pkg.GetMainApp() {
		if !devPrj.HasMatchingConfigForTarget(buildConfig, buildTarget) {
			continue
		}
		project := NewProjectFromDevProject(devPrj, devPrj.Configs)
		projectNameToIndex[devPrj.Name] = len(projects)
		projects = append(projects, project)
	}

	for _, devPrj := range a.Pkg.GetMainLib() {
		if !devPrj.HasMatchingConfigForTarget(buildConfig, buildTarget) {
			continue
		}
		project := NewProjectFromDevProject(devPrj, devPrj.Configs)
		projectNameToIndex[devPrj.Name] = len(projects)
		projects = append(projects, project)
	}

	for _, devPrj := range a.Pkg.GetLibraries() {
		if !devPrj.HasMatchingConfigForTarget(buildConfig, buildTarget) {
			continue
		}
		project := NewProjectFromDevProject(devPrj, devPrj.Configs)
		projectNameToIndex[devPrj.Name] = len(projects)
		projects = append(projects, project)
	}

	for _, devPrj := range a.Pkg.GetTestLib() {
		if !devPrj.HasMatchingConfigForTarget(buildConfig, buildTarget) {
			continue
		}
		project := NewProjectFromDevProject(devPrj, devPrj.Configs)
		projectNameToIndex[devPrj.Name] = len(projects)
		projects = append(projects, project)
	}

	for _, devPrj := range a.Pkg.GetUnittest() {
		if !devPrj.HasMatchingConfigForTarget(buildConfig, buildTarget) {
			continue
		}
		project := NewProjectFromDevProject(devPrj, devPrj.Configs)
		projectNameToIndex[devPrj.Name] = len(projects)
		projects = append(projects, project)
	}

	// Now fix all project dependencies
	prjDependencyList := denv.NewDevProjectList()
	for i := 0; i < len(projects); i++ {
		prj := projects[i]
		prjDependencyList.Reset()
		prj.DevProject.CollectProjectDependencies(prjDependencyList)
		// Add dependencies as libraries
		for _, depPrj := range prjDependencyList.Values {
			if idx, ok := projectNameToIndex[depPrj.Name]; ok {
				prj.Dependencies = append(prj.Dependencies, projects[idx])
			} else {
				// A dependency project should have matching config + target
				if !depPrj.HasMatchingConfigForTarget(buildConfig, buildTarget) {
					//corepkg.LogInfof("Dependency project %s does not have a matching config for target %s and build %s, skipping", depPrj.Name, buildTarget.String(), buildConfig.String())
					continue
				}
				depProject := NewProjectFromDevProject(depPrj, depPrj.Configs)
				projectNameToIndex[depPrj.Name] = len(projects)
				projects = append(projects, depProject)
				prj.Dependencies = append(prj.Dependencies, depProject)
			}
		}
	}

	// Glob all source files for each project
	exclusionFilter := denv.NewExclusionFilter(buildTarget)
	for _, prj := range projects {
		prj.GlobSourceFiles(exclusionFilter.IsExcluded)
	}

	// Collect all variables for each project

	return projects, nil
}

func (a *App) prepareToolchainVars() (vars *corepkg.Vars) {
	if a.BuildTarget.Arduino() && a.BuildTarget.Esp32() {
		vars = corepkg.NewVars(corepkg.VarsFormatCurlyBraces)
		a.Pkg.GetVars(a.BuildTarget, a.BuildConfig, a.Config.TargetBoard, vars)
	} else if a.BuildTarget.Arduino() && a.BuildTarget.Esp8266() {
		vars = corepkg.NewVars(corepkg.VarsFormatCurlyBraces)
		a.Pkg.GetVars(a.BuildTarget, a.BuildConfig, a.Config.TargetBoard, vars)
	} else if a.BuildTarget.Windows() {
		vars = corepkg.NewVars(corepkg.VarsFormatCurlyBraces)
		a.Pkg.GetVars(a.BuildTarget, a.BuildConfig, a.Config.TargetBoard, vars)
	} else if a.BuildTarget.Mac() {
		vars = corepkg.NewVars(corepkg.VarsFormatCurlyBraces)
		a.Pkg.GetVars(a.BuildTarget, a.BuildConfig, a.Config.TargetBoard, vars)
	}
	return vars
}

func (a *App) createToolchain(projectName string, projectBuildPath string) (tc toolchain.Environment, err error) {
	if a.BuildTarget.Arduino() && a.BuildTarget.Esp32() {
		return toolchain.NewArduinoEsp32Toolchainv2(a.PkgVars.Copy(), projectName, projectBuildPath), nil
	} else if a.BuildTarget.Arduino() && a.BuildTarget.Esp8266() {
		return toolchain.NewArduinoEsp8266Toolchain(a.PkgVars.Copy(), projectName, projectBuildPath), nil
	} else if a.BuildTarget.Windows() {
		arch := runtime.GOARCH
		return toolchain.NewWinMsdev(a.PkgVars.Copy(), projectName, projectBuildPath, arch)
	} else if a.BuildTarget.Mac() {
		arch := runtime.GOARCH
		return toolchain.NewDarwinClangv2(a.PkgVars.Copy(), projectName, projectBuildPath, arch), nil
	} else {
		err = corepkg.LogErrorf(os.ErrNotExist, "error, %s as a build target on %s is not supported", a.BuildTarget.Os().String(), runtime.GOOS)
	}
	return nil, err
}

func (a *App) SetToolchain(p *Project, buildPath string) (err error) {
	if a.PkgVars == nil {
		a.PkgVars = a.prepareToolchainVars()
	}
	tc, err := a.createToolchain(p.DevProject.Name, p.GetBuildPath(buildPath))
	if err != nil {
		return err
	}
	p.Toolchain = tc
	return nil
}
