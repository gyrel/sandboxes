# Nested Docker Engine Technical Design

## 1. Context and Objective
Gyrel aims to support running a Nested Docker Engine inside its managed microVMs (libkrun/nerdbox) for Docker-in-Docker (DinD) parity. Currently, this feature is blocked because previous iterations applied overly broad capabilities and cgroup access to *all* workloads. The objective of this design is to detail the secure implementation of Nested Docker, utilizing explicit opt-in profiles and least-privilege principles.

## 2. Current State and Findings
Based on the codebase analysis (`PLAN.md`, `build/README.md`, `ADR-0007-rust-components.md`):
- **Kernel Networking:** The required kernel netfilter configurations (`CONFIG_NETFILTER_XTABLES`, `CONFIG_NFT_COMPAT`, `addrtype`, `conntrack`, `MASQUERADE`) for Docker's bridge are already applied via `libkrunfw-netfilter-xtables-aarch64.patch`.
- **Multi-layer Support:** `nerdbox-gpt-threshold.patch` allows up to 128 layers (or 25 on Linux), which handles the multiple layers of Docker image formats.
- **Removed Unsafe Patch:** The old `nerdbox-rheic-cgroup-caps.patch` was removed because it unconditionally added `CAP_SYS_ADMIN`, `CAP_NET_ADMIN`, `CAP_SYS_MODULE`, `CAP_SYS_PTRACE`, dropped `NoNewPrivileges`, and did a Read-Write bind of `/sys/fs/cgroup` for every guest workload.

## 3. Required Implementation

### 3.1. Opt-in Profile (Daemon / CLI)
Nested Docker must not be enabled globally.
- **Trigger:** We will use the label `com.docker.sandboxes.start-docker=true` on the workload, or a specific CLI flag (e.g., `--docker`).
- **Propagation:** The `sandboxesd` daemon must detect this trigger and pass a specific annotation or profile flag through the containerd client down to the `nerdbox` shim.

### 3.2. Cgroup and Capabilities (nerdbox shim / crun)
We need a new patch for `nerdbox` (e.g., `nerdbox-nested-docker.patch`) that evaluates the task annotations:
- **Condition:** If the annotation `com.docker.sandboxes.start-docker=true` is present.
- **Action:** 
  1. Add `CAP_SYS_ADMIN` and `CAP_NET_ADMIN` to the container's capabilities.
  2. Map `/sys/fs/cgroup` as a Read-Write bind mount inside the container namespace.
  3. Ensure `NoNewPrivileges` is only disabled for this specific Docker profile.
- **Validation:** Normal workloads without the annotation must retain the default, locked-down capability set and read-only (or hidden) cgroup filesystem.

### 3.3. Volume Quota and Storage
- Support an ext4 `/var/lib/docker` volume quota. As noted in `PLAN.md` (P1.10), we must ensure the storage for the nested docker daemon uses a dedicated volume to prevent rootfs exhaustion.
- The `nerdbox` shim should mount a dedicated block device or virtiofs path for `/var/lib/docker`.

## 4. Proposed `nerdbox` Patch Draft
To safely enable cgroups and capabilities in `nerdbox` based on an annotation, a patch against `nerdbox` (modifying `internal/shim/task/create.go` or similar) would look like:

```diff
--- a/internal/shim/task/create.go
+++ b/internal/shim/task/create.go
@@ -XX,XX +XX,XX @@ func (s *Service) Create(ctx context.Context, req *taskapi.CreateTaskRequest) (*
+       isDocker := req.Annotations["com.docker.sandboxes.start-docker"] == "true"
+       if isDocker {
+           // 1. Inject CAP_SYS_ADMIN and CAP_NET_ADMIN
+           // 2. Inject /sys/fs/cgroup RW mount
+           // 3. Clear NoNewPrivileges for this spec
+           enableNestedDockerProfile(spec)
+       }
```

## 5. Validation and Acceptance Criteria
1. **Positive Control:** A workload with `com.docker.sandboxes.start-docker=true` can run `docker run alpine`, build images, and route egress traffic.
2. **Negative Control:** A standard workload without the annotation must *fail* to escalate privileges, access `/sys/fs/cgroup` as RW, or observe `CAP_SYS_ADMIN`.
3. **Host Socket Absence:** Ensure the host Docker socket is never mounted into the guest VM.
