# Github Activity (CLI)

A simple comamand-line application written in Go to fetch and display public events for a specific Github user. This app uses the Github Events API and provides a quick overview of public recent actions.

# Instalation (Linux)
```
git clone git@github.com:HigorRamosM/github-activity.git
cd github-activity
go build -o github-activity
chmod +x github-activity
```

# Instalation (Windows)
```
git clone git@github.com:HigorRamosM/github-activity.git
cd github-activity
go build -o github-activity.exe
```

To run, use:
```
github-activity (linux)
.\github-activity.exe (windows)
```

# Usage
The CLI accepts a single argument: the Github username.
## Example
```
github-activity username
```
## Output
```
2026/01/22 - pushed to username/new-repo
2026/01/20 - starred otheruser/repo
2026/01/18 - created repo: username/new-repo
```

https://roadmap.sh/projects/github-user-activity
