# mozey/machina

Cross-platform typing tutor inspired by [stamina](https://typingsoft.com/stamina.htm), specifically the [alternative finger positioning](https://typingsoft.com/typing.htm)

My motivation for doing this project is partly to learn the underlying technologies as described in [ARCHITECTURE.md](ARCHITECTURE.md), and to practise developing with artificial intelligence. See [AGENTS.md](AGENTS.md) and [spec dir](spec/)

## Quick Start

```sh
git clone https://github.com/mozey/machina.git
cd $PRO_PATH/machina

# Install Go dependencies
go mod tidy

# Install frontend dependencies (Deno + Vite, no Node/npm)
cd frontend && deno install && cd ..

# Build the app (single Go binary under bin/)
wails3 build

# Run the binary (macOS/Linux; bin/machina.exe on Windows)
./bin/machina

# Verify: the window opens and shows the schema version, and machina.db
# is created next to the binary
sqlite3 bin/machina.db 'select value from meta where key="schema_version";'
```
