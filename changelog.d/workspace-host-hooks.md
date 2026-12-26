### Added

- Learn when a terminal of a `pkg/workspace` has the keyboard with `OnKeyboardFocus`.
- Name a pane with `Workspace.RenamePane`, which its header shows instead of the directory, and open a tab without going to it with `OpenOptions.Background`.
- Read what is selected in a pane with `Workspace.SelectedText` and gray out a `Command` with `Disabled`. (#35)
- Keep text readable on any background in a `pkg/workspace` with `Settings.MinimumContrast`. (#40)
- Ask before the user closes a pane or tab of a `pkg/workspace` with `Options.BeforeClose`. (#32)
