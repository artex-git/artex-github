# artex-github

Self-hosted sandbox policy validator and workspace manifest kit for **ARTEX** (`BaaRai/ARTEX` / `artex-global`)—a model-agnostic, multi-agent security assessment platform with containerized execution, evidence-backed finding tracking, asset graphs, and human-in-the-loop approval gates.

> [!IMPORTANT]
> Authorized security labs and owned assets only. This kit provides scope-validation and sandbox configuration helpers without exploit payloads.

<p align="center">
<img width="1280" height="800" alt="images1" src="https://github.com/user-attachments/assets/e4de153c-5435-4a44-8307-67f5d12fcfc4" />
<img width="1280" height="800" alt="images2" src="https://github.com/user-attachments/assets/eb90d159-dbad-4389-8812-f989c1791aa4" />

## Sandbox Scope & Approval Controls (Go)

- **CIDR & Host Allowlist (`internal/policy/scope.go`)** — enforces explicit target allowlists and blocks out-of-scope domains before task dispatch.
- **Approval Gate Manifest (`configs/sandbox.yaml`)** — requires manual operator approval records for active interception or state-changing actions.
<img width="1280" height="800" alt="images3" src="https://github.com/user-attachments/assets/7dc5359d-d638-4fcb-8902-7d7ee6a5efbf" />
<img width="1280" height="800" alt="images4" src="https://github.com/user-attachments/assets/f9008a80-be2d-4deb-8024-1818c8d69e26" />

```bash
go run ./cmd/artex-sandbox --target lab.internal.local --allow lab.internal.local
```

<p align="center">
<img width="1280" height="800" alt="images5" src="https://github.com/user-attachments/assets/f951f4d5-e969-4cb9-83a6-26d1b8b7e67f" />
