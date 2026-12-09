# Clay command-line reference

Clay builds and manages projects described by a ccode package.

## Common commands

### Build

`clay build`

Build matching libraries followed by executable projects, using the settings in `clay.json`.

### Build with an explicit configuration

`clay build --build debug-dev-test`

This selects the `debug-dev-test` configuration regardless of the build value in `clay.json`.

### Clean

`clay clean`

Remove and recreate the matching project build directories.

## Build configurations

A build configuration is written as `<build>-<variant>[-<mode>]`. 

The build is `debug` or `release`; the variant is `dev` or `final`; and the optional mode is `none`, `test`, or `profile`. If the mode is omitted, it defaults to `none`. These components select build settings and defines; selecting test mode does not itself run tests.

Common configurations include:

- `debug-dev-test`: debug build, development variant, test mode.
- `debug-dev`: debug build, development variant, default (`none`) mode.
- `release-dev-test`: release build, development variant, test mode.
- `release-dev`: release build, development variant, default (`none`) mode.

These are common examples, not the complete set of configurations. Projects can define which configurations they support.

## Usage

`clay <command> [options]`

Run `clay help`, `clay -h`, or `clay --help` to print this document. These top-level help forms exit successfully. Missing commands, unknown commands, invalid options, and command-specific help such as `clay build --help` produce an error and a nonzero exit status.

## General commands

### Build

`clay build [-p <project>] [--os <os>] [--build <config>] [--arch <arch>]`

Build matching libraries followed by executable projects. Use `-p all` to select all projects.

### Clean

`clay clean [-p <project>] [--os <os>] [--build <config>] [--arch <arch>]`

### Generate build information

`clay build-info [-p <project>] [--os <os>] [--build <config>] [--arch <arch>]`

Generate `buildinfo.h` and `buildinfo.cpp` for matching projects.

### Generate a Visual Studio workspace

`clay generate --dev vs2022 [--arch <arch>] [--build <config>] [-p <startup-project>] [--output <directory>]`

- `--dev` is required. The supported value is `vs2022`.
- `--arch` defaults to `x64` and accepts `x86`, `x64`, `arm32`, or `arm64`.
- `--build` optionally limits generation to one build configuration.
- `-p` selects the startup project.
- `--output` overrides the generated workspace directory.

### List project libraries

`clay list-libraries`

### Print the version

`clay version`

## Shared build options

The `build`, `build-info`, and `clean` commands share these options:

- `-p <project>` selects a project. `all` is normalized to all projects.
- `--os <os>` selects a target OS: `native`, `windows`, `darwin`, or `linux`.
- `--arch <arch>` selects a target architecture, such as `x64`, `amd64`, or `arm64`.
- `--build <config>` selects a build configuration.

Options omitted on the command line are loaded from `clay.json` in the current directory. Clay stores the resolved `project`, `os`, `arch`, and `build` values back into that file.

- The default build configuration is `debug-dev-test`.
- The default OS and architecture follow the host platform.

Long options are shown with two dashes. Go's flag syntax also accepts a single dash for long option names.

## Arduino

Arduino builds target ESP32 or ESP8266 boards. A board can be selected with `--board`; specifying it implies the Arduino target OS.

### Build, clean, and build information

`clay build [--build <config>] [--arch <esp32|esp8266>] [--board <board>]`
clay clean [--build <config>] [--arch <esp32|esp8266>] [--board <board>]
clay build-info [--build <config>] [--arch <esp32|esp8266>] [--board <board>]

- `--os arduino` selects the Arduino target explicitly.
- The default Arduino architecture is `esp32`.
- The default board is `esp32` for ESP32 and `generic` for ESP8266.
- The selected Arduino board is stored in `clay.json`.

### Flash

`clay flash [-p <project>] [--build <config>] [--arch <arch>] [--board <board>]`

Flash an Arduino executable. When exactly one executable matches, Clay selects it automatically.

### Monitor a serial port

`clay monitor [-p <serial-port>] [-b <baud>]`

The serial port defaults to `/dev/ttyUSB0` and baud defaults to `115200`. The monitor command is currently a placeholder and performs no monitoring.

### Identify a connected board

`clay identify`

Identify a connected ESP32 board and write `board_info.json`.

### List boards

`clay list-boards [--arch <arch>] [--board <name>] [--max <matches>]`

The board defaults to `esp32` and maximum matches defaults to `10`.

### List flash sizes

`clay list-flash-sizes [--arch <arch>] [--board <name>]`

The board defaults to `esp32`.

### Print board information

`clay board-info [--arch <arch>] [--board <name>] [--max <matches>]`

The board defaults to `esp32` and maximum matches defaults to `10`.
