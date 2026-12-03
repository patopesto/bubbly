# Bubbly

[![documentation](https://pkg.go.dev/badge/gitlab.com/patopest/bubbly.svg)](https://pkg.go.dev/gitlab.com/patopest/bubbly)
[![lib version](https://img.shields.io/gitlab/v/tag/patopest%2Fbubbly?label=latest)](https://gitlab.com/patopest/bubbly/-/tags)
![coverage](https://gitlab.com/patopest/bubbly/badges/master/coverage.svg)
[![license](https://img.shields.io/badge/License-MIT-green.svg)](https://opensource.org/licenses/MIT)

My collection of [Bubble Tea](https://github.com/charmbracelet/bubbletea) components similar to [Bubbles](https://github.com/charmbracelet/bubbles)

```bash
go get gitlab.com/patopest/bubbly
```

## Table

![bubbly table demo](examples/table/demo.gif)

Filterable and sortable infinite table with plenty of customisation options

- [Example](./examples/table)

## Development

### Running Tests

```bash
task tests

# With coverage report
task coverage
```

### Code Quality

```bash
task check
```

This formats, lints, and type-checks the code.


## Related Projects

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - The TUI library
- [Bubbles](https://github.com/charmbracelet/bubbles) - A collection of UI components for Bubble Tea
- [bubble-table](https://github.com/Evertras/bubble-table) - A great existing table library
= [VHS](https://github.com/charmbracelet/vhs) - A fun terminal GIF rendering tool
