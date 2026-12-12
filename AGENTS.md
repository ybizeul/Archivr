# Agent Guidelines

## Commit Messages

Always use [Conventional Commits](https://www.conventionalcommits.org/) for all commit messages in this repository. Release changelogs are generated automatically from commit messages by GoReleaser (`.goreleaser.yaml`).

Format:

```text
<type>[optional scope][optional !]: <description>
```

Common types:
- `feat`: new feature
- `fix`: bug fix
- `perf`: performance improvement
- `refactor`: code change that neither fixes a bug nor adds a feature
- `docs`: documentation only changes
- `test`: adding or updating tests
- `build`: changes affecting the build system or external dependencies
- `ci`: CI/CD configuration and workflow changes
- `chore`: other maintenance tasks that don't modify source or test files
