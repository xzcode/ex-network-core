# EX Network Core: repository and display-name migration

The existing GitHub repository was renamed in place to [xzcode/ex-network-core](https://github.com/xzcode/ex-network-core), retaining repository ID 1474143072. The public product name is **EX Network Core**. The former name Network Core EX remains a historical alias.

This is a naming-only change. No branch was merged, no pinned dependency or runtime security policy changed, and no release or deployment was made. All original branch acceptance statuses remain unchanged. Existing application and package IDs, Go module/import paths, command names, service names, protocol identifiers, state/credential locations and locked artwork are compatibility identities, not public branding. The old names intentionally remain wherever required by these contracts. Prior commits and their hashes are retained, including the core revision pinned by EX Battle.

## SDK compatibility

The Go module remains `github.com/xzcode/network-core-ex`. Both EX Network and EX Battle must retain their existing module declarations and exact pinned dependency revisions; use the canonical repository URL for human navigation. Renaming the module itself would be a separate compatibility migration. No changes to network code, codec formats, Go dependencies or security acceptance gates are included.
