---
name: map-repo
description: Use when you need to know who calls a function, or what a function calls, in a repo that the DaVinci knowledge base has no code map for (search_knowledge finds no code-<repo>/ pages for it).
---

# Map a repo into DaVinci

DaVinci serves code maps for the repos in its `code-maps.txt`: pages under `code-<name>/`, refreshed from each repo's `main`. For any other repo (a private one, a fork, a branch, something just cloned), make a local map with CallTree.

DaVinci on this machine: `{{DAVINCI}}`

1. **Check first.** Run `search_knowledge` with the function name. If a hit is under `code-<repo>/` or `code-local-<repo>/` and the code hasn't changed since, use it and stop.
2. **Name it.** Take `<name>` from the repo folder name: lowercase it, and turn every character outside `a-z0-9-` into `-`.
3. **Map it.** Write into DaVinci, never into the repo being mapped:

   ```bash
   uvx --from git+https://github.com/Blacklotus89898/CallTree@v1 calltree <repo path> --kb --repo-name <name> --out "{{DAVINCI}}/code-maps/local-<name>"
   ```

   Re-running the same command refreshes the map. It only removes files its last run wrote.
4. **Mount it.** In `{{DAVINCI}}/knowledge.env`, make sure `KB_MOUNTS` (a `;`-separated list) holds `code-local-<name>=code-maps/local-<name>/kb`. Replace an older entry with the same name, keep every other entry, and add the line if there is none. `scripts/code-maps` keeps `code-local-*` entries.
5. **Tell the user** to restart the session, so DaVinci indexes the new pages. Until then, read the pages directly from `code-maps/local-<name>/kb/<path>.md`.

Rules:
- Never commit the output, and never write it inside the mapped repo. A private repo's map stays on this machine.
- Read the marks as the pages define them: `?` = guessed by name and `??` = ambiguous, so check those in the code before relying on them. Unresolved calls are not listed, so a missing caller doesn't prove there are none.
