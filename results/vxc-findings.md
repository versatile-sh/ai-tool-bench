# The findings of vxc and golangci-lint on 100 Go repositories

**The idea.** Let both linters check the same repository and compare the two lists, finding by finding.

**Question.** Does vxc report exactly the findings that golangci-lint reports when both read the same configuration?

**This test claims no saving.** The case asks whether two lists are the same. More or fewer findings are neither a gain nor a loss.

## How this test is built

|  |  |
|---|---|
| **Test** | Go linting |
| **Jobs** | The 100 Go repositories with the most stars (list of 28 November 2026), each at a fixed commit. Five were left out before the run, because they have no Go module at the top: golang/go, microsoft/TypeScript, dokku/dokku and two books. 62 repositories bring a configuration for golangci-lint; the other 38 are checked with the default rules of golangci-lint. Seven repositories that began as copies of each other, such as Terraform and OpenTofu, count as three |
| **Runs** | 1 per linter and repository, golangci-lint first |
| **Agent** | none: the linters run directly |
| **Model** | none |
| **What counts as quality** | The same list of findings as golangci-lint: file, line, column, linter and text of every finding, and the same exit code. golangci-lint is the reference, so it counts as right. A repository where there is nothing to compare is not counted. |
| **Who judges** | a program compares the two lists of findings |
| **What keeps the sides apart** | one machine of GitHub Actions per repository, with 4 processors and Ubuntu 26.04; the same files, the same Go 1.27.5 and the same configuration for both. vxc reads the configuration of golangci-lint as it is. In both, the limits on the number of findings are switched off |
| **Who measured** | the makers of vxc, who also make this benchmark; it recomputes the counts from the record of every comparison. To repeat the check of one repository on your own Linux machine, install Go 1.27.5, git and a C compiler, clone github.com/versatile-sh/vxc, check out its commit eca62ad3 and run this command there: GOWORK=$PWD/bench/go.work go run ./bench/cmd/vxaccept one spf13/cobra |
| **Measured without an interest in the result** | **no**: measured by the project of the tool |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Published, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | We make vxc, and we measured it ourselves. golangci-lint counts as right, also where it is wrong, and nobody checked whether the findings are useful. Where the code does not build on the test machine, both linters report only build errors, so such a repository says little about the rules. golangci-lint then names only some of the packages that fail, and vxc may name others. The public notes of these tests count eight repositories where golangci-lint itself gave other findings in another run, so a second run can give other counts. For a linter that vxc does not know, it starts golangci-lint itself and adds those findings; the record does not say where that happened. The report of the run counts it as a known difference when both linters stop with the same error code, and a full disk of the test machine as an unknown one. Here both count as nothing to compare. The run ended as failed on GitHub because of the full disk. The record also holds times, but golangci-lint always ran first and both linters share the build cache of Go, so they are no test of speed. The tested commit eca62ad3 differs from release 0.6.1 only in four Portuguese pages of the documentation. Version tested: vxc 0.6.1 against golangci-lint 2.16.0. The newest releases on 24 December 2026 are vxc 0.6.1 and golangci-lint 2.16.0. |

## What a job looks like

### What the report of the run says about every repository that is not equal

Copied without a change from [its source](https://github.com/versatile-labs/acceptance/blob/1bd4ea3491292a6b4d5285ec233ba64c55e658d7/results/vxc-eca62ad3/go1.27.5/top100-2026-11-28/runs/51491756260/parity-report.md).

```text
 Repository | Stars | Config | Go files | vxc path | Verdict | Matched | golangci-lint | vxlint | Differences 
 fatedier/frp | 110838 | v2 | 383 | vxc-readthrough | known (typecheck 1 / 2, no benchmark) | 1 | 1 | 2 | known 1 
 netdata/netdata | 81668 | none | 4644 | vxc-readthrough | known (typecheck 1 / 2, no benchmark) | 1 | 1 | 2 | known 1 
 MHSanaei/3x-ui | 50819 | v2 | 1145 | vxc-readthrough | known (typecheck 1 / 1, no benchmark) | 0 | 1 | 1 | known 2 
 mudler/LocalAI | 50592 | v2 | 6296 | vxc-readthrough | known | 0 | 0 | 0 | known 2 
 pingcap/tidb | 40782 | v2 | 4615 | vxc-readthrough | different (typecheck 1 / 1, no benchmark) | 0 | 1 | 1 | extra-finding 1, missing-finding 1 
 photoprism/photoprism | 40484 | v2 | 3204 | vxc-readthrough | known (typecheck 1 / 3, no benchmark) | 0 | 1 | 3 | known 4 
 binwiederhier/ntfy | 35794 | none | 302 | vxc-readthrough | known (typecheck 1 / 1, no benchmark) | 0 | 1 | 1 | known 2 
 ehang-io/nps | 34256 | none | 62 | vxc-readthrough | known (typecheck 2 / 1, no benchmark) | 1 | 2 | 1 | known 1 
 cockroachdb/cockroach | 32640 | none | 9439 | vxc-readthrough | known (typecheck 1 / 3, no benchmark) | 1 | 1 | 3 | known 2 
 sipeed/picoclaw | 30176 | v2 | 868 | vxc-readthrough | known (typecheck 1 / 1, no benchmark) | 0 | 1 | 1 | known 1 
 goharbor/harbor | 29817 | v2 | 1617 | vxc-readthrough | known (typecheck 1 / 2, no benchmark) | 1 | 1 | 2 | known 1 
```

## Scoreboard

| Side | Quality | findings | findings, typical change | build errors | build errors, typical change | found by both | found by both, typical change |
|---|---|---|---|---|---|---|---|
| golangci-lint (the reference) | same findings: 98 of 98 (100.0%, interval 96.2% to 100.0%) | 37,867 | the reference | 26 | the reference | 37,888 | the reference |
| vxc | same findings: 89 of 98 (90.8%, interval 83.5% to 95.1%) | 37,867 | 0.0% (0.0% to 0.0%) | 32 | +16.9% (+0.2% to +45.4%) | 37,888 | 0.0% (0.0% to 0.0%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has, and each change is against the reference, golangci-lint: 62 of the 100 repositories bring a configuration for it, and vxc promises the same findings. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

## How to read the numbers

- **Quality** is how often the job was still done right, or how much of the original information is still there. A saving is good only when quality held.
- **Held** means that a loss of quality of 10 points or more is excluded, or that nothing is missing where everything was counted. **Not proven** means that the runs are too few to exclude that loss, even when none of them failed.
- **In most examples** is all that a verdict claims: the tool was better, or worse, more often than luck explains. When some examples stayed the same, the verdict speaks only about the others and says how many did not change. It is no promise for the average or for a bill, because a few examples can change much more than all others. For that, read the typical change with its interval, the total and the worst item.
- **Typical change** is the geometric mean of the changes, in which every item weighs the same and halving and doubling cancel out: -20% means that a typical item became one fifth smaller.
- **95% interval** is the range that the data leave open for the typical change. If the whole test were repeated many times with other examples of the same kind, about 95 of 100 such ranges should hold the true change. Where a few examples change far more than the others, it is fewer. A wide range means an unsure answer.
- **Too few to tell** means fewer than 6 independent items: even if all of them got better, luck alone does that too often. Items that resemble each other, such as three searches in the same project, count as one.
- **Solid** means that the answer about the saving stayed the same when any single item was removed, when the random draws changed, when a second test was used, when a second token counter was used and when all questions of the test were asked at once, and that the items with a quality check give the same answer as the others. A solid "not proven" only means that these data never give a clear answer.
- **Fragile** means that at least one of these attempts changed the answer, so do not rely on it alone.

## Verdicts and their proof

### vxc vs golangci-lint

**Thesis.** vxc reports every finding of golangci-lint and no other one.

**Verdict: no change, but quality got worse (same findings).**

**Quality first**

- same findings: 89 of 98 (90.8%, interval 83.5% to 95.1%), against 98 of 98 (100.0%, interval 96.2% to 100.0%); difference -9.2 points, 95% interval -16.5 to -3.5: worse

**Evidence for the thesis**

- findings: typically 0.0%; 95% interval: 0.0% to 0.0%

**Evidence against it, or that weakens it**

- quality, same findings: worse
- better in 0 items, worse in 0, equal in 56; a fair coin would split 0 items at least this unevenly with probability 1.0000
- 56 of 58 items did not change at all; the median change is 0.0%
- 42 item(s) had no usable number on both sides and were left out
- build errors: +16.9% (+0.2% to +45.4%), not proven
- found by both: 0.0% (0.0% to 0.0%), no change

**Attempts to overturn the answer on findings: solid**

- remove any single item: same verdict in 56 of 56 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 1.0000 in 10,000 random draws, which agrees
- ask all 1 questions of this test at once: the coin test becomes 1.0000

**What would change the answer on findings:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on findings:** any change at all, because all items gave the same change. The number holds for a test that asks one question.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| vxc vs golangci-lint | same findings | 98 of 98 (100.0%, interval 96.2% to 100.0%) | 89 of 98 (90.8%, interval 83.5% to 95.1%) | -9.2 points, 95% interval -16.5 to -3.5 | 0 / 9 / 89 | 0.0039 | **worse** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| vxc vs golangci-lint | findings | 37,867 | 37,867 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 56 | 1.0000 | 42 | no change |
| vxc vs golangci-lint | build errors | 26 | 32 | +23.1% | 0.0% | +16.9% | +0.2% to +45.4% | 1 / 5 / 17 | 0.2188 | 77 | not proven |
| vxc vs golangci-lint | found by both | 37,888 | 37,888 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 75 | 1.0000 | 23 | no change |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: findings

| Item | golangci-lint | vxc |
|---|---|---|
| `1Panel-dev/1Panel` | 0 | 0 |
| `99designs/aws-vault` | 198 | 198 |
| `AlistGo/alist` | 0 | 0 |
| `FiloSottile/mkcert` | 18 | 18 |
| `IceWhaleTech/CasaOS` | 0 | 0 |
| `JuliusBrussee/caveman` | 662 | 662 |
| `MHSanaei/3x-ui` | 0 | 0 |
| `QuantumNous/new-api` | 0 | 0 |
| `SagerNet/sing-box` | 2 | 2 |
| `Tencent/WeKnora` | 5,185 | 5,185 |
| `The-Vibe-Company/quivr` | 536 | 536 |
| `TheAlgorithms/Go` | 32 | 32 |
| `Wei-Shaw/sub2api` | 12 | 12 |
| `XIU2/CloudflareSpeedTest` | 29 | 29 |
| `XTLS/Xray-core` | 1,653 | 1,653 |
| `abiosoft/colima` | 0 | 0 |
| `alibaba/open-code-review` | 464 | 464 |
| `aquasecurity/trivy` | 2 | 2 |
| `authelia/authelia` | 9 | 9 |
| `avelino/awesome-go` | 8 | 8 |
| `beego/beego` | 710 | 710 |
| `binwiederhier/ntfy` | 0 | 0 |
| `caddyserver/caddy` | 4 | 4 |
| `charmbracelet/bubbletea` | 0 | 0 |
| `chubin/wttr.in` | 0 | 0 |
| `cli/cli` | 0 | 0 |
| `cockroachdb/cockroach` | 0 | 0 |
| `danielmiessler/Fabric` | 316 | 316 |
| `derailed/k9s` | 0 | 0 |
| `docker/compose` | 1 | 1 |
| `ehang-io/nps` | 0 | 0 |
| `etcd-io/etcd` | 65 | 65 |
| `ethereum/go-ethereum` | 0 | 0 |
| `evanw/esbuild` | 151 | 151 |
| `fatedier/frp` | 0 | 0 |
| `gin-gonic/gin` | 10 | 10 |
| `github/github-mcp-server` | 3 | 3 |
| `gitleaks/gitleaks` | 2 | 2 |
| `glanceapp/glance` | 44 | 44 |
| `go-gitea/gitea` | 0 | 0 |
| `go-gorm/gorm` | 510 | 510 |
| `go-playground/validator` | 0 | 0 |
| `gofiber/fiber` | 9 | 9 |
| `gogs/gogs` | 1 | 1 |
| `goharbor/harbor` | 0 | 0 |
| `gohugoio/hugo` | 993 | 993 |
| `grafana/k6` | 1 | 1 |
| `halfrost/LeetCode-Go` | 274 | 274 |
| `harness/harness` | 0 | 0 |
| `hashicorp/consul` | 34 | 34 |
| `hashicorp/terraform` | 1,927 | 1,927 |
| `hashicorp/vault` | 4,050 | 4,050 |
| `helm/helm` | 0 | 0 |
| `iawia002/lux` | 70 | 70 |
| `infiniflow/ragflow` | 0 | 0 |
| `istio/istio` | 1,254 | 1,254 |
| `jesseduffield/lazydocker` | 36 | 36 |
| `jesseduffield/lazygit` | 0 | 0 |
| `juanfont/headscale` | 6 | 6 |
| `junegunn/fzf` | 132 | 132 |
| `k3s-io/k3s` | 178 | 178 |
| `kubernetes/kubernetes` | 7,025 | 7,025 |
| `kubernetes/minikube` | 0 | 0 |
| `labstack/echo` | 1 | 1 |
| `micro-editor/micro` | 254 | 254 |
| `milvus-io/milvus` | 0 | 0 |
| `moby/moby` | 13 | 13 |
| `mudler/LocalAI` | no data | no data |
| `multica-ai/multica` | 3,907 | 3,907 |
| `nektos/act` | 7 | 7 |
| `netbirdio/netbird` | 0 | 0 |
| `netdata/netdata` | 0 | 0 |
| `ollama/ollama` | 0 | 0 |
| `opentofu/opentofu` | 0 | 0 |
| `photoprism/photoprism` | 0 | 0 |
| `pingcap/tidb` | no data | no data |
| `podman-container-tools/podman` | 0 | 0 |
| `projectdiscovery/nuclei` | 0 | 0 |
| `prometheus/prometheus` | 1 | 1 |
| `rclone/rclone` | 0 | 0 |
| `restic/restic` | 0 | 0 |
| `robertkrimen/otto` | 2,267 | 2,267 |
| `router-for-me/CLIProxyAPI` | 1,563 | 1,563 |
| `schollz/croc` | 607 | 607 |
| `seaweedfs/seaweedfs` | 0 | 0 |
| `segmentio/kafka-go` | 52 | 52 |
| `sipeed/picoclaw` | 0 | 0 |
| `spf13/cobra` | 0 | 0 |
| `spf13/viper` | 1 | 1 |
| `syncthing/syncthing` | 0 | 0 |
| `tailscale/tailscale` | 56 | 56 |
| `traefik/traefik` | 4 | 4 |
| `usememos/memos` | 2 | 2 |
| `v2fly/v2ray-core` | 1,098 | 1,098 |
| `v2ray/v2ray-core` | 606 | 606 |
| `vxcontrol/pentagi` | 4 | 4 |
| `wagoodman/dive` | 0 | 0 |
| `wailsapp/wails` | 0 | 0 |
| `yetone/magpie` | 0 | 0 |
| `zeromicro/go-zero` | 808 | 808 |

## Every item: build errors

| Item | golangci-lint | vxc |
|---|---|---|
| `1Panel-dev/1Panel` | 1 | 1 |
| `99designs/aws-vault` | 0 | 0 |
| `AlistGo/alist` | 1 | 1 |
| `FiloSottile/mkcert` | 0 | 0 |
| `IceWhaleTech/CasaOS` | 1 | 1 |
| `JuliusBrussee/caveman` | 0 | 0 |
| `MHSanaei/3x-ui` | 1 | 1 |
| `QuantumNous/new-api` | 1 | 1 |
| `SagerNet/sing-box` | 0 | 0 |
| `Tencent/WeKnora` | 0 | 0 |
| `The-Vibe-Company/quivr` | 0 | 0 |
| `TheAlgorithms/Go` | 0 | 0 |
| `Wei-Shaw/sub2api` | 0 | 0 |
| `XIU2/CloudflareSpeedTest` | 0 | 0 |
| `XTLS/Xray-core` | 0 | 0 |
| `abiosoft/colima` | 0 | 0 |
| `alibaba/open-code-review` | 0 | 0 |
| `aquasecurity/trivy` | 0 | 0 |
| `authelia/authelia` | 0 | 0 |
| `avelino/awesome-go` | 0 | 0 |
| `beego/beego` | 0 | 0 |
| `binwiederhier/ntfy` | 1 | 1 |
| `caddyserver/caddy` | 0 | 0 |
| `charmbracelet/bubbletea` | 0 | 0 |
| `chubin/wttr.in` | 1 | 1 |
| `cli/cli` | 0 | 0 |
| `cockroachdb/cockroach` | 1 | 3 |
| `danielmiessler/Fabric` | 0 | 0 |
| `derailed/k9s` | 0 | 0 |
| `docker/compose` | 0 | 0 |
| `ehang-io/nps` | 2 | 1 |
| `etcd-io/etcd` | 0 | 0 |
| `ethereum/go-ethereum` | 0 | 0 |
| `evanw/esbuild` | 0 | 0 |
| `fatedier/frp` | 1 | 2 |
| `gin-gonic/gin` | 0 | 0 |
| `github/github-mcp-server` | 0 | 0 |
| `gitleaks/gitleaks` | 0 | 0 |
| `glanceapp/glance` | 0 | 0 |
| `go-gitea/gitea` | 0 | 0 |
| `go-gorm/gorm` | 0 | 0 |
| `go-playground/validator` | 0 | 0 |
| `gofiber/fiber` | 0 | 0 |
| `gogs/gogs` | 0 | 0 |
| `goharbor/harbor` | 1 | 2 |
| `gohugoio/hugo` | 0 | 0 |
| `grafana/k6` | 0 | 0 |
| `halfrost/LeetCode-Go` | 0 | 0 |
| `harness/harness` | 1 | 1 |
| `hashicorp/consul` | 0 | 0 |
| `hashicorp/terraform` | 0 | 0 |
| `hashicorp/vault` | 0 | 0 |
| `helm/helm` | 0 | 0 |
| `iawia002/lux` | 0 | 0 |
| `infiniflow/ragflow` | 1 | 1 |
| `istio/istio` | 0 | 0 |
| `jesseduffield/lazydocker` | 0 | 0 |
| `jesseduffield/lazygit` | 0 | 0 |
| `juanfont/headscale` | 0 | 0 |
| `junegunn/fzf` | 0 | 0 |
| `k3s-io/k3s` | 0 | 0 |
| `kubernetes/kubernetes` | 0 | 0 |
| `kubernetes/minikube` | 0 | 0 |
| `labstack/echo` | 0 | 0 |
| `micro-editor/micro` | 0 | 0 |
| `milvus-io/milvus` | 1 | 1 |
| `moby/moby` | 0 | 0 |
| `mudler/LocalAI` | no data | no data |
| `multica-ai/multica` | 0 | 0 |
| `nektos/act` | 0 | 0 |
| `netbirdio/netbird` | 2 | 2 |
| `netdata/netdata` | 1 | 2 |
| `ollama/ollama` | 0 | 0 |
| `opentofu/opentofu` | 0 | 0 |
| `photoprism/photoprism` | 1 | 3 |
| `pingcap/tidb` | no data | no data |
| `podman-container-tools/podman` | 2 | 2 |
| `projectdiscovery/nuclei` | 0 | 0 |
| `prometheus/prometheus` | 0 | 0 |
| `rclone/rclone` | 0 | 0 |
| `restic/restic` | 0 | 0 |
| `robertkrimen/otto` | 0 | 0 |
| `router-for-me/CLIProxyAPI` | 0 | 0 |
| `schollz/croc` | 0 | 0 |
| `seaweedfs/seaweedfs` | 1 | 1 |
| `segmentio/kafka-go` | 0 | 0 |
| `sipeed/picoclaw` | 1 | 1 |
| `spf13/cobra` | 0 | 0 |
| `spf13/viper` | 0 | 0 |
| `syncthing/syncthing` | 1 | 1 |
| `tailscale/tailscale` | 0 | 0 |
| `traefik/traefik` | 0 | 0 |
| `usememos/memos` | 0 | 0 |
| `v2fly/v2ray-core` | 0 | 0 |
| `v2ray/v2ray-core` | 0 | 0 |
| `vxcontrol/pentagi` | 0 | 0 |
| `wagoodman/dive` | 0 | 0 |
| `wailsapp/wails` | 1 | 1 |
| `yetone/magpie` | 1 | 1 |
| `zeromicro/go-zero` | 0 | 0 |

## Every item: found by both

| Item | golangci-lint | vxc |
|---|---|---|
| `1Panel-dev/1Panel` | 1 | 1 |
| `99designs/aws-vault` | 198 | 198 |
| `AlistGo/alist` | 1 | 1 |
| `FiloSottile/mkcert` | 18 | 18 |
| `IceWhaleTech/CasaOS` | 1 | 1 |
| `JuliusBrussee/caveman` | 662 | 662 |
| `MHSanaei/3x-ui` | 0 | 0 |
| `QuantumNous/new-api` | 1 | 1 |
| `SagerNet/sing-box` | 2 | 2 |
| `Tencent/WeKnora` | 5,185 | 5,185 |
| `The-Vibe-Company/quivr` | 536 | 536 |
| `TheAlgorithms/Go` | 32 | 32 |
| `Wei-Shaw/sub2api` | 12 | 12 |
| `XIU2/CloudflareSpeedTest` | 29 | 29 |
| `XTLS/Xray-core` | 1,653 | 1,653 |
| `abiosoft/colima` | 0 | 0 |
| `alibaba/open-code-review` | 464 | 464 |
| `aquasecurity/trivy` | 2 | 2 |
| `authelia/authelia` | 9 | 9 |
| `avelino/awesome-go` | 8 | 8 |
| `beego/beego` | 710 | 710 |
| `binwiederhier/ntfy` | 0 | 0 |
| `caddyserver/caddy` | 4 | 4 |
| `charmbracelet/bubbletea` | 0 | 0 |
| `chubin/wttr.in` | 1 | 1 |
| `cli/cli` | 0 | 0 |
| `cockroachdb/cockroach` | 1 | 1 |
| `danielmiessler/Fabric` | 316 | 316 |
| `derailed/k9s` | 0 | 0 |
| `docker/compose` | 1 | 1 |
| `ehang-io/nps` | 1 | 1 |
| `etcd-io/etcd` | 65 | 65 |
| `ethereum/go-ethereum` | 0 | 0 |
| `evanw/esbuild` | 151 | 151 |
| `fatedier/frp` | 1 | 1 |
| `gin-gonic/gin` | 10 | 10 |
| `github/github-mcp-server` | 3 | 3 |
| `gitleaks/gitleaks` | 2 | 2 |
| `glanceapp/glance` | 44 | 44 |
| `go-gitea/gitea` | 0 | 0 |
| `go-gorm/gorm` | 510 | 510 |
| `go-playground/validator` | 0 | 0 |
| `gofiber/fiber` | 9 | 9 |
| `gogs/gogs` | 1 | 1 |
| `goharbor/harbor` | 1 | 1 |
| `gohugoio/hugo` | 993 | 993 |
| `grafana/k6` | 1 | 1 |
| `halfrost/LeetCode-Go` | 274 | 274 |
| `harness/harness` | 1 | 1 |
| `hashicorp/consul` | 34 | 34 |
| `hashicorp/terraform` | 1,927 | 1,927 |
| `hashicorp/vault` | 4,050 | 4,050 |
| `helm/helm` | 0 | 0 |
| `iawia002/lux` | 70 | 70 |
| `infiniflow/ragflow` | 1 | 1 |
| `istio/istio` | 1,254 | 1,254 |
| `jesseduffield/lazydocker` | 36 | 36 |
| `jesseduffield/lazygit` | 0 | 0 |
| `juanfont/headscale` | 6 | 6 |
| `junegunn/fzf` | 132 | 132 |
| `k3s-io/k3s` | 178 | 178 |
| `kubernetes/kubernetes` | 7,025 | 7,025 |
| `kubernetes/minikube` | 0 | 0 |
| `labstack/echo` | 1 | 1 |
| `micro-editor/micro` | 254 | 254 |
| `milvus-io/milvus` | 1 | 1 |
| `moby/moby` | 13 | 13 |
| `mudler/LocalAI` | no data | no data |
| `multica-ai/multica` | 3,907 | 3,907 |
| `nektos/act` | 7 | 7 |
| `netbirdio/netbird` | 2 | 2 |
| `netdata/netdata` | 1 | 1 |
| `ollama/ollama` | 0 | 0 |
| `opentofu/opentofu` | 0 | 0 |
| `photoprism/photoprism` | 0 | 0 |
| `pingcap/tidb` | no data | no data |
| `podman-container-tools/podman` | 2 | 2 |
| `projectdiscovery/nuclei` | 0 | 0 |
| `prometheus/prometheus` | 1 | 1 |
| `rclone/rclone` | 0 | 0 |
| `restic/restic` | 0 | 0 |
| `robertkrimen/otto` | 2,267 | 2,267 |
| `router-for-me/CLIProxyAPI` | 1,563 | 1,563 |
| `schollz/croc` | 607 | 607 |
| `seaweedfs/seaweedfs` | 1 | 1 |
| `segmentio/kafka-go` | 52 | 52 |
| `sipeed/picoclaw` | 0 | 0 |
| `spf13/cobra` | 0 | 0 |
| `spf13/viper` | 1 | 1 |
| `syncthing/syncthing` | 1 | 1 |
| `tailscale/tailscale` | 56 | 56 |
| `traefik/traefik` | 4 | 4 |
| `usememos/memos` | 2 | 2 |
| `v2fly/v2ray-core` | 1,098 | 1,098 |
| `v2ray/v2ray-core` | 606 | 606 |
| `vxcontrol/pentagi` | 4 | 4 |
| `wagoodman/dive` | 0 | 0 |
| `wailsapp/wails` | 1 | 1 |
| `yetone/magpie` | 1 | 1 |
| `zeromicro/go-zero` | 808 | 808 |

## Every item: same findings

| Item | golangci-lint | vxc |
|---|---|---|
| `1Panel-dev/1Panel` | 1 of 1 | 1 of 1 |
| `99designs/aws-vault` | 1 of 1 | 1 of 1 |
| `AlistGo/alist` | 1 of 1 | 1 of 1 |
| `FiloSottile/mkcert` | 1 of 1 | 1 of 1 |
| `IceWhaleTech/CasaOS` | 1 of 1 | 1 of 1 |
| `JuliusBrussee/caveman` | 1 of 1 | 1 of 1 |
| `MHSanaei/3x-ui` | 1 of 1 | 0 of 1 |
| `QuantumNous/new-api` | 1 of 1 | 1 of 1 |
| `SagerNet/sing-box` | 1 of 1 | 1 of 1 |
| `Tencent/WeKnora` | 1 of 1 | 1 of 1 |
| `The-Vibe-Company/quivr` | 1 of 1 | 1 of 1 |
| `TheAlgorithms/Go` | 1 of 1 | 1 of 1 |
| `Wei-Shaw/sub2api` | 1 of 1 | 1 of 1 |
| `XIU2/CloudflareSpeedTest` | 1 of 1 | 1 of 1 |
| `XTLS/Xray-core` | 1 of 1 | 1 of 1 |
| `abiosoft/colima` | 1 of 1 | 1 of 1 |
| `alibaba/open-code-review` | 1 of 1 | 1 of 1 |
| `aquasecurity/trivy` | 1 of 1 | 1 of 1 |
| `authelia/authelia` | 1 of 1 | 1 of 1 |
| `avelino/awesome-go` | 1 of 1 | 1 of 1 |
| `beego/beego` | 1 of 1 | 1 of 1 |
| `binwiederhier/ntfy` | 1 of 1 | 0 of 1 |
| `caddyserver/caddy` | 1 of 1 | 1 of 1 |
| `charmbracelet/bubbletea` | 1 of 1 | 1 of 1 |
| `chubin/wttr.in` | 1 of 1 | 1 of 1 |
| `cli/cli` | 1 of 1 | 1 of 1 |
| `cockroachdb/cockroach` | 1 of 1 | 0 of 1 |
| `danielmiessler/Fabric` | 1 of 1 | 1 of 1 |
| `derailed/k9s` | 1 of 1 | 1 of 1 |
| `docker/compose` | 1 of 1 | 1 of 1 |
| `ehang-io/nps` | 1 of 1 | 0 of 1 |
| `etcd-io/etcd` | 1 of 1 | 1 of 1 |
| `ethereum/go-ethereum` | 1 of 1 | 1 of 1 |
| `evanw/esbuild` | 1 of 1 | 1 of 1 |
| `fatedier/frp` | 1 of 1 | 0 of 1 |
| `gin-gonic/gin` | 1 of 1 | 1 of 1 |
| `github/github-mcp-server` | 1 of 1 | 1 of 1 |
| `gitleaks/gitleaks` | 1 of 1 | 1 of 1 |
| `glanceapp/glance` | 1 of 1 | 1 of 1 |
| `go-gitea/gitea` | 1 of 1 | 1 of 1 |
| `go-gorm/gorm` | 1 of 1 | 1 of 1 |
| `go-playground/validator` | 1 of 1 | 1 of 1 |
| `gofiber/fiber` | 1 of 1 | 1 of 1 |
| `gogs/gogs` | 1 of 1 | 1 of 1 |
| `goharbor/harbor` | 1 of 1 | 0 of 1 |
| `gohugoio/hugo` | 1 of 1 | 1 of 1 |
| `grafana/k6` | 1 of 1 | 1 of 1 |
| `halfrost/LeetCode-Go` | 1 of 1 | 1 of 1 |
| `harness/harness` | 1 of 1 | 1 of 1 |
| `hashicorp/consul` | 1 of 1 | 1 of 1 |
| `hashicorp/terraform` | 1 of 1 | 1 of 1 |
| `hashicorp/vault` | 1 of 1 | 1 of 1 |
| `helm/helm` | 1 of 1 | 1 of 1 |
| `iawia002/lux` | 1 of 1 | 1 of 1 |
| `infiniflow/ragflow` | 1 of 1 | 1 of 1 |
| `istio/istio` | 1 of 1 | 1 of 1 |
| `jesseduffield/lazydocker` | 1 of 1 | 1 of 1 |
| `jesseduffield/lazygit` | 1 of 1 | 1 of 1 |
| `juanfont/headscale` | 1 of 1 | 1 of 1 |
| `junegunn/fzf` | 1 of 1 | 1 of 1 |
| `k3s-io/k3s` | 1 of 1 | 1 of 1 |
| `kubernetes/kubernetes` | 1 of 1 | 1 of 1 |
| `kubernetes/minikube` | 1 of 1 | 1 of 1 |
| `labstack/echo` | 1 of 1 | 1 of 1 |
| `micro-editor/micro` | 1 of 1 | 1 of 1 |
| `milvus-io/milvus` | 1 of 1 | 1 of 1 |
| `moby/moby` | 1 of 1 | 1 of 1 |
| `mudler/LocalAI` | not measured | not measured |
| `multica-ai/multica` | 1 of 1 | 1 of 1 |
| `nektos/act` | 1 of 1 | 1 of 1 |
| `netbirdio/netbird` | 1 of 1 | 1 of 1 |
| `netdata/netdata` | 1 of 1 | 0 of 1 |
| `ollama/ollama` | 1 of 1 | 1 of 1 |
| `opentofu/opentofu` | 1 of 1 | 1 of 1 |
| `photoprism/photoprism` | 1 of 1 | 0 of 1 |
| `pingcap/tidb` | not measured | not measured |
| `podman-container-tools/podman` | 1 of 1 | 1 of 1 |
| `projectdiscovery/nuclei` | 1 of 1 | 1 of 1 |
| `prometheus/prometheus` | 1 of 1 | 1 of 1 |
| `rclone/rclone` | 1 of 1 | 1 of 1 |
| `restic/restic` | 1 of 1 | 1 of 1 |
| `robertkrimen/otto` | 1 of 1 | 1 of 1 |
| `router-for-me/CLIProxyAPI` | 1 of 1 | 1 of 1 |
| `schollz/croc` | 1 of 1 | 1 of 1 |
| `seaweedfs/seaweedfs` | 1 of 1 | 1 of 1 |
| `segmentio/kafka-go` | 1 of 1 | 1 of 1 |
| `sipeed/picoclaw` | 1 of 1 | 0 of 1 |
| `spf13/cobra` | 1 of 1 | 1 of 1 |
| `spf13/viper` | 1 of 1 | 1 of 1 |
| `syncthing/syncthing` | 1 of 1 | 1 of 1 |
| `tailscale/tailscale` | 1 of 1 | 1 of 1 |
| `traefik/traefik` | 1 of 1 | 1 of 1 |
| `usememos/memos` | 1 of 1 | 1 of 1 |
| `v2fly/v2ray-core` | 1 of 1 | 1 of 1 |
| `v2ray/v2ray-core` | 1 of 1 | 1 of 1 |
| `vxcontrol/pentagi` | 1 of 1 | 1 of 1 |
| `wagoodman/dive` | 1 of 1 | 1 of 1 |
| `wailsapp/wails` | 1 of 1 | 1 of 1 |
| `yetone/magpie` | 1 of 1 | 1 of 1 |
| `zeromicro/go-zero` | 1 of 1 | 1 of 1 |

## What the source says about an item

| Item | Note |
|---|---|
| `1Panel-dev/1Panel` | The code does not build on the test machine. Both report the same build errors. |
| `AlistGo/alist` | The code does not build on the test machine. Both report the same build errors. |
| `IceWhaleTech/CasaOS` | The code does not build on the test machine. Both report the same build errors. |
| `MHSanaei/3x-ui` | The code does not build on the test machine. The two do not report the same build errors. |
| `QuantumNous/new-api` | The code does not build on the test machine. Both report the same build errors. |
| `binwiederhier/ntfy` | The code does not build on the test machine. The two do not report the same build errors. |
| `chubin/wttr.in` | The code does not build on the test machine. Both report the same build errors. |
| `cockroachdb/cockroach` | The code does not build on the test machine. The two do not report the same build errors. |
| `ehang-io/nps` | The code does not build on the test machine. The two do not report the same build errors. |
| `fatedier/frp` | The code does not build on the test machine. The two do not report the same build errors. |
| `goharbor/harbor` | The code does not build on the test machine. The two do not report the same build errors. |
| `harness/harness` | The code does not build on the test machine. Both report the same build errors. |
| `infiniflow/ragflow` | The code does not build on the test machine. Both report the same build errors. |
| `milvus-io/milvus` | The code does not build on the test machine. Both report the same build errors. |
| `mudler/LocalAI` | Both linters stop with the same error code and report nothing, so there is nothing to compare. |
| `netbirdio/netbird` | The code does not build on the test machine. Both report the same build errors. |
| `netdata/netdata` | The code does not build on the test machine. The two do not report the same build errors. |
| `photoprism/photoprism` | The code does not build on the test machine. The two do not report the same build errors. |
| `pingcap/tidb` | golangci-lint ran out of disk space on the test machine, so there is nothing to compare. |
| `podman-container-tools/podman` | The code does not build on the test machine. Both report the same build errors. |
| `seaweedfs/seaweedfs` | The code does not build on the test machine. Both report the same build errors. |
| `sipeed/picoclaw` | The code does not build on the test machine. The two do not report the same build errors. |
| `syncthing/syncthing` | The code does not build on the test machine. Both report the same build errors. |
| `wailsapp/wails` | The code does not build on the test machine. Both report the same build errors. |
| `yetone/magpie` | The code does not build on the test machine. Both report the same build errors. |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| comparisons | https://raw.githubusercontent.com/versatile-labs/acceptance/1bd4ea3491292a6b4d5285ec233ba64c55e658d7/results/vxc-eca62ad3/go1.27.5/top100-2026-11-28/runs/51491756260/parity-comparisons.jsonl | `31d0bbd78e8a62042cfa1a4c93272343a324a034f2afb992bf7fc1ced9b287b4` |
| report | https://raw.githubusercontent.com/versatile-labs/acceptance/1bd4ea3491292a6b4d5285ec233ba64c55e658d7/results/vxc-eca62ad3/go1.27.5/top100-2026-11-28/runs/51491756260/parity-report.md | `fc5c19e9718cd389221587444bb61426580543e9d6387f5a95531ddec88a7b56` |
| changes | https://raw.githubusercontent.com/versatile-sh/vxc/eca62ad35e3dd7a0a3c2796123058d33f0f75b1e/CHANGELOG.md | `09b93896fa74a427b8e99a80965aad8b60be74de976914fac27eb915d020da5d` |
