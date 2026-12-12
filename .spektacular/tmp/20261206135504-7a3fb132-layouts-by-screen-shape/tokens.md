Per task:
- **Rule and tablet moves:** ~60k (High).
- **Tablet sheet:** ~50k (High).
- **Phone upright:** ~60k (High).
- **Compact:** ~30k (Medium).
- **Phone sideways:** ~50k (High).
- **Tablet upright:** ~60k (High).
- **Table and live checks:** ~35k (Medium).
- **What's new:** ~5k (Low).
- **Baselines and full suites:** ~15k (Low).

The total is about 365k tokens. The layout tasks form a chain because each edits `App.svelte`'s grids and card sizes, `Side.svelte` and `Strip.svelte`. Keep each of those files to one agent at a time.
