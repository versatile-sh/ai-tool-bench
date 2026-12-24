# vxc on 69 Go repositories, again with nothing changed

**The idea.** Run both linters once more on the same files, so that each can answer from its cache, and compare what they find and how long they take.

**Question.** When nothing changed since the last check, does vxc answer again in less time than golangci-lint and report the same problems?

## How this test is built

|  |  |
|---|---|
| **Test** | Go linting |
| **Jobs** | 69 of the 100 Go repositories with the most stars (list of 28 November 2026), each at a fixed commit. Left out before the first run: 24 whose code does not compile completely on the test machine, 6 with a configuration for version 1 of golangci-lint, and one that fails in both linters. Seven repositories that began as copies of each other, such as Terraform and OpenTofu, count as three |
| **Runs** | 3 per linter and repository, each on another rented machine: a full check, one added line, a second check, and then the run that counts, with nothing changed since the second; golangci-lint goes first in two runs and vxc in one |
| **Agent** | none: the linters run directly |
| **Model** | none |
| **What counts as quality** | The same findings as golangci-lint in all three runs of a repository: file, line, column, linter and text, and the same exit code. golangci-lint is the reference, so it counts as right. |
| **Who judges** | GNU time and the memory counter of Linux; a program compares the two lists of findings |
| **What keeps the sides apart** | the same machine of GitHub Actions with 4 processors, 16 GB of memory and Ubuntu 26.04, the same files, the same Go and the same configuration for both; each linter has its own caches, filled only by its own earlier runs; packages are downloaded before, and nothing is downloaded during a run |
| **Who measured** | the makers of vxc, who also make this benchmark; it recomputes the statistics from the raw runs. To repeat the test with one repository on your own Linux machine, install Go, git, jq, yq 4, Python 3 and GNU time, clone github.com/versatile-labs/acceptance, check out its commit a4135fde and run these two commands there: scripts/vxaccept/tools.sh versatile-labs/acceptance vxaccept-eca62ad3 tools; TOOLS=tools TAG=vxaccept-eca62ad3 OUT=out WORK_ROOT=work taskset -c 0-3 scripts/vxaccept/bench-pair.sh spf13/cobra 1 tools |
| **Measured without an interest in the result** | **no**: measured by the project of the tool |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Published, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | We make vxc, and we measured it ourselves. An earlier check of the same versions on all 100 repositories found equal lists of findings in 89, other build errors in 9 and nothing to compare in 2; these 11 are among the 31 left out here. So the score for quality is favourable and says little about other code. Here one repository gave unequal lists. In Tencent/WeKnora up to 30 of the 5,253 lines have two findings, and each linter shows one of them. vxc showed the same ones in every run; golangci-lint changed its choice from run to run and never agreed fully with vxc. Nobody checked whether the findings are useful. The clock moves in steps of 10 ms, and vxc needed only 20 ms in the smallest repositories, so their share is rough: with 10 ms more for vxc in every repository, the typical change would be 72.4% less time instead of 74.7%. The machines are rented: the same golangci-lint, run twice on one of them, once took 17% longer, and vxc once took 40 ms and then 20 ms. Which linter went first changed the result by less than half a point. Memory is the peak of all processes of a linter together with the files that Linux keeps for them; for the largest process alone it is 49.1% lower. In 11 of the 69 repositories vxc needs more memory, up to 70.5% more in gofiber/fiber. The tested commit eca62ad3 differs from release 0.6.1 only in four Portuguese pages of the documentation. Version tested: vxc 0.6.1 against golangci-lint 2.16.0. The newest releases on 24 December 2026 are vxc 0.6.1 and golangci-lint 2.16.0. |

## What a job looks like

### The exact command of each linter, from the script that measured them

Copied without a change from [its source](https://github.com/versatile-labs/acceptance/blob/a4135fde342fcf33b283e1034efb40edf97a124f/scripts/vxaccept/bench.sh#L486).

```text
    local gl_args=(run)
    if [ "$config" = none ]; then
      gl_args+=(--no-config)
    else
      gl_args+=(-c "$config_arg")
    fi
    gl_args+=(
      "--output.json.path=$raw_json"
      --path-mode=abs
      --show-stats=false
      --issues-exit-code=1
      --max-issues-per-linter=0
      --max-same-issues=0
      --timeout=0
      ./...
    )
    echo "bench: [$phase] golangci-lint ${gl_args[*]}"
    (cd "$workdir" && "${runner[@]}" "$gnu_time" -v -o "$time_file" timeout --signal=INT --kill-after=120 "${limit_s}s" env "$tools/golangci-lint" "${gl_args[@]}") \
      >"$stdout_file" 2>"$stderr_file"
    code=$?
    local vx_args=(-format json)
    if [ "$config" = none ]; then
      vx_args+=(-no-config)
    else
      # Measure the same configured workload even if vxlint would discover another config.
      vx_args+=(-config "$config_arg")
    fi
    vx_args+=(
      -max-issues-per-linter=0
      -max-same-issues=0
      -timeout=0
      .
    )
    : >"$peer_log" || return 1
    echo "bench: [$phase] vxlint ${vx_args[*]}"
    (cd "$workdir" && "${runner[@]}" "$gnu_time" -v -o "$time_file" timeout --signal=INT --kill-after=120 "${limit_s}s" \
      env "PATH=$peer_probe:$PATH" "VXBENCH_PEER_LOG=$peer_log" "VXBENCH_PEER_REAL=$tools/golangci-lint" \
      "$tools/vxlint" "${vx_args[@]}") \
      >"$raw_json" 2>"$stderr_file"
    code=$?
```

## Scoreboard

| Side | Quality | time in ms | time in ms, typical change | processor time in ms | processor time in ms, typical change | peak memory in KiB | peak memory in KiB, typical change |
|---|---|---|---|---|---|---|---|
| golangci-lint (the reference) | same findings: 69 of 69 (100.0%, interval 94.7% to 100.0%) | 86,120 | the reference | 231,740 | the reference | 9,400,418 | the reference |
| vxc | same findings: 68 of 69 (98.6%, interval 92.2% to 99.7%) | 34,540 | -74.7% (-79.5% to -69.5%) | 79,130 | -79.8% (-84.2% to -75.0%) | 7,055,164 | -46.4% (-54.2% to -37.3%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has, and each change is against the reference, golangci-lint: 42 of the 69 repositories bring a configuration for it, and vxc promises the same findings. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

**Thesis.** vxc answers again sooner than golangci-lint when nothing changed.

**Verdict: faster in most examples, and quality held.**

**Quality first**

- same findings: 68 of 69 (98.6%, interval 92.2% to 99.7%), against 69 of 69 (100.0%, interval 94.7% to 100.0%); difference -1.4 points, 95% interval -7.8 to +4.0: held

**Evidence for the thesis**

- quality, same findings: held
- time in ms: typically -74.7%; 95% interval: -79.5% to -69.5%
- better in 65 items, worse in 0, equal in 0; a fair coin would split 65 items at least this unevenly with probability < 0.0001
- processor time in ms: -79.8% (-84.2% to -75.0%), faster
- peak memory in KiB: -46.4% (-54.2% to -37.3%), less memory

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on time in ms: solid**

- remove any single item: same verdict in 65 of 65 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 in 10,000 random draws, which agrees
- ask all 1 questions of this test at once: the coin test becomes < 0.0001

**What would change the answer on time in ms:** an interval that reaches 0% (it now ends at -69.5%).

**What this test could have seen on time in ms:** a real change of -30.3% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| vxc vs golangci-lint | same findings | 69 of 69 (100.0%, interval 94.7% to 100.0%) | 68 of 69 (98.6%, interval 92.2% to 99.7%) | -1.4 points, 95% interval -7.8 to +4.0 | 0 / 1 / 68 | 1.0000 | **held** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| vxc vs golangci-lint | time in ms | 86,120 | 34,540 | -59.9% | -67.6% | -74.7% | -79.5% to -69.5% | 65 / 0 / 0 | < 0.0001 | 0 | faster |
| vxc vs golangci-lint | processor time in ms | 231,740 | 79,130 | -65.9% | -73.3% | -79.8% | -84.2% to -75.0% | 65 / 0 / 0 | < 0.0001 | 0 | faster |
| vxc vs golangci-lint | peak memory in KiB | 9,400,418 | 7,055,164 | -24.9% | -38.3% | -46.4% | -54.2% to -37.3% | 55 / 10 / 0 | < 0.0001 | 0 | less memory |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Published claims, recomputed

| Claim | Published | Recomputed | Matches | Published in |
|---|---|---|---|---|
| vxc vs golangci-lint, time in ms, median_change_pct | -67.53 | -67.6 | yes | bench-own-config.md of the same run in versatile-labs/acceptance: golangci-lint takes 3.08 times as long as vxc, the median of 68 repositories, run by run, without the one with unequal lists |
| vxc vs golangci-lint, processor time in ms, median_change_pct | -72.83 | -73.3 | yes | bench-own-config.md of the same run in versatile-labs/acceptance: golangci-lint uses 3.68 times the processor time of vxc, the median of 68 repositories, run by run, without the one with unequal lists |
| vxc vs golangci-lint, peak memory in KiB, median_change_pct | -37.89 | -38.3 | yes | bench-own-config.md of the same run in versatile-labs/acceptance: golangci-lint uses 1.61 times the memory of vxc, the median of 68 repositories, run by run, without the one with unequal lists |

## Every item: time in ms

| Item | golangci-lint | vxc |
|---|---|---|
| `FiloSottile/mkcert` | 220 | 20 |
| `JuliusBrussee/caveman` | 1,060 | 450 |
| `SagerNet/sing-box` | 760 | 400 |
| `Tencent/WeKnora` | 2,960 | 1,110 |
| `The-Vibe-Company/quivr` | 820 | 290 |
| `Wei-Shaw/sub2api` | 1,920 | 720 |
| `XIU2/CloudflareSpeedTest` | 320 | 20 |
| `XTLS/Xray-core` | 830 | 470 |
| `abiosoft/colima` | 670 | 90 |
| `alibaba/open-code-review` | 740 | 240 |
| `aquasecurity/trivy` | 2,900 | 1,720 |
| `authelia/authelia` | 1,600 | 570 |
| `avelino/awesome-go` | 280 | 60 |
| `beego/beego` | 580 | 40 |
| `caddyserver/caddy` | 850 | 300 |
| `charmbracelet/bubbletea` | 250 | 30 |
| `cli/cli` | 1,150 | 380 |
| `danielmiessler/Fabric` | 730 | 220 |
| `derailed/k9s` | 1,940 | 460 |
| `docker/compose` | 1,290 | 80 |
| `etcd-io/etcd` | 420 | 50 |
| `ethereum/go-ethereum` | 1,230 | 1,120 |
| `evanw/esbuild` | 470 | 30 |
| `gin-gonic/gin` | 380 | 130 |
| `github/github-mcp-server` | 880 | 210 |
| `gitleaks/gitleaks` | 420 | 110 |
| `glanceapp/glance` | 270 | 60 |
| `go-gitea/gitea` | 2,390 | 1,010 |
| `go-gorm/gorm` | 500 | 30 |
| `go-playground/validator` | 270 | 20 |
| `gofiber/fiber` | 910 | 460 |
| `gogs/gogs` | 880 | 220 |
| `gohugoio/hugo` | 1,210 | 470 |
| `grafana/k6` | 830 | 660 |
| `halfrost/LeetCode-Go` | 720 | 90 |
| `hashicorp/consul` | 2,620 | 1,040 |
| `hashicorp/terraform` | 1,940 | 1,220 |
| `hashicorp/vault` | 2,720 | 850 |
| `helm/helm` | 1,210 | 60 |
| `istio/istio` | 3,150 | 1,390 |
| `jesseduffield/lazygit` | 750 | 390 |
| `juanfont/headscale` | 1,700 | 460 |
| `junegunn/fzf` | 380 | 150 |
| `k3s-io/k3s` | 2,180 | 710 |
| `kubernetes/kubernetes` | 5,890 | 3,520 |
| `kubernetes/minikube` | 1,400 | 450 |
| `labstack/echo` | 340 | 90 |
| `micro-editor/micro` | 410 | 90 |
| `moby/moby` | 2,230 | 1,690 |
| `multica-ai/multica` | 2,540 | 900 |
| `nektos/act` | 630 | 120 |
| `ollama/ollama` | 1,040 | 730 |
| `opentofu/opentofu` | 2,030 | 1,170 |
| `projectdiscovery/nuclei` | 1,750 | 590 |
| `prometheus/prometheus` | 1,500 | 450 |
| `rclone/rclone` | 1,890 | 1,350 |
| `restic/restic` | 900 | 80 |
| `router-for-me/CLIProxyAPI` | 1,670 | 920 |
| `schollz/croc` | 550 | 150 |
| `spf13/cobra` | 430 | 30 |
| `spf13/viper` | 660 | 30 |
| `tailscale/tailscale` | 1,910 | 890 |
| `traefik/traefik` | 2,280 | 700 |
| `usememos/memos` | 1,340 | 330 |
| `v2fly/v2ray-core` | 840 | 500 |
| `v2ray/v2ray-core` | 570 | 290 |
| `vxcontrol/pentagi` | 1,350 | 440 |
| `wagoodman/dive` | 530 | 20 |
| `zeromicro/go-zero` | 1,140 | 400 |

## Every item: processor time in ms

| Item | golangci-lint | vxc |
|---|---|---|
| `FiloSottile/mkcert` | 380 | 20 |
| `JuliusBrussee/caveman` | 2,990 | 1,050 |
| `SagerNet/sing-box` | 2,030 | 890 |
| `Tencent/WeKnora` | 8,290 | 2,520 |
| `The-Vibe-Company/quivr` | 2,200 | 590 |
| `Wei-Shaw/sub2api` | 4,920 | 1,460 |
| `XIU2/CloudflareSpeedTest` | 660 | 20 |
| `XTLS/Xray-core` | 2,120 | 1,070 |
| `abiosoft/colima` | 1,530 | 180 |
| `alibaba/open-code-review` | 2,010 | 540 |
| `aquasecurity/trivy` | 8,210 | 3,640 |
| `authelia/authelia` | 3,960 | 1,440 |
| `avelino/awesome-go` | 630 | 130 |
| `beego/beego` | 1,520 | 50 |
| `caddyserver/caddy` | 2,380 | 700 |
| `charmbracelet/bubbletea` | 440 | 40 |
| `cli/cli` | 3,050 | 960 |
| `danielmiessler/Fabric` | 2,030 | 470 |
| `derailed/k9s` | 5,160 | 1,120 |
| `docker/compose` | 2,450 | 200 |
| `etcd-io/etcd` | 1,100 | 60 |
| `ethereum/go-ethereum` | 3,450 | 2,390 |
| `evanw/esbuild` | 1,170 | 30 |
| `gin-gonic/gin` | 950 | 270 |
| `github/github-mcp-server` | 1,850 | 410 |
| `gitleaks/gitleaks` | 1,010 | 210 |
| `glanceapp/glance` | 630 | 110 |
| `go-gitea/gitea` | 6,100 | 2,130 |
| `go-gorm/gorm` | 1,030 | 30 |
| `go-playground/validator` | 660 | 40 |
| `gofiber/fiber` | 2,120 | 1,270 |
| `gogs/gogs` | 2,500 | 510 |
| `gohugoio/hugo` | 3,160 | 860 |
| `grafana/k6` | 2,270 | 1,640 |
| `halfrost/LeetCode-Go` | 1,730 | 140 |
| `hashicorp/consul` | 7,900 | 2,540 |
| `hashicorp/terraform` | 5,280 | 2,470 |
| `hashicorp/vault` | 7,820 | 1,810 |
| `helm/helm` | 3,150 | 130 |
| `istio/istio` | 8,590 | 2,970 |
| `jesseduffield/lazygit` | 2,020 | 920 |
| `juanfont/headscale` | 4,290 | 1,210 |
| `junegunn/fzf` | 870 | 320 |
| `k3s-io/k3s` | 6,270 | 1,620 |
| `kubernetes/kubernetes` | 16,740 | 8,410 |
| `kubernetes/minikube` | 3,570 | 930 |
| `labstack/echo` | 820 | 180 |
| `micro-editor/micro` | 960 | 170 |
| `moby/moby` | 6,320 | 4,240 |
| `multica-ai/multica` | 6,550 | 2,000 |
| `nektos/act` | 1,430 | 260 |
| `ollama/ollama` | 3,050 | 1,950 |
| `opentofu/opentofu` | 6,040 | 2,610 |
| `projectdiscovery/nuclei` | 5,290 | 1,400 |
| `prometheus/prometheus` | 4,210 | 1,160 |
| `rclone/rclone` | 5,190 | 3,370 |
| `restic/restic` | 2,520 | 190 |
| `router-for-me/CLIProxyAPI` | 4,610 | 2,290 |
| `schollz/croc` | 1,460 | 360 |
| `spf13/cobra` | 880 | 50 |
| `spf13/viper` | 1,310 | 50 |
| `tailscale/tailscale` | 5,340 | 1,900 |
| `traefik/traefik` | 6,830 | 1,880 |
| `usememos/memos` | 3,650 | 780 |
| `v2fly/v2ray-core` | 2,240 | 1,230 |
| `v2ray/v2ray-core` | 1,350 | 620 |
| `vxcontrol/pentagi` | 3,750 | 1,000 |
| `wagoodman/dive` | 1,460 | 30 |
| `zeromicro/go-zero` | 3,290 | 890 |

## Every item: peak memory in KiB

| Item | golangci-lint | vxc |
|---|---|---|
| `FiloSottile/mkcert` | 62,136 | 12,759 |
| `JuliusBrussee/caveman` | 87,828 | 58,317 |
| `SagerNet/sing-box` | 111,749 | 70,748 |
| `Tencent/WeKnora` | 242,166 | 211,528 |
| `The-Vibe-Company/quivr` | 106,834 | 67,963 |
| `Wei-Shaw/sub2api` | 137,073 | 101,284 |
| `XIU2/CloudflareSpeedTest` | 76,759 | 12,769 |
| `XTLS/Xray-core` | 99,205 | 75,182 |
| `abiosoft/colima` | 97,782 | 27,412 |
| `alibaba/open-code-review` | 94,239 | 59,730 |
| `aquasecurity/trivy` | 296,980 | 393,902 |
| `authelia/authelia` | 112,026 | 103,475 |
| `avelino/awesome-go` | 75,530 | 25,160 |
| `beego/beego` | 87,849 | 20,972 |
| `caddyserver/caddy` | 94,515 | 61,430 |
| `charmbracelet/bubbletea` | 65,085 | 15,821 |
| `cli/cli` | 143,237 | 94,157 |
| `danielmiessler/Fabric` | 109,711 | 64,092 |
| `derailed/k9s` | 187,781 | 107,960 |
| `docker/compose` | 109,066 | 29,071 |
| `etcd-io/etcd` | 86,292 | 16,865 |
| `ethereum/go-ethereum` | 137,636 | 214,231 |
| `evanw/esbuild` | 81,418 | 17,388 |
| `gin-gonic/gin` | 81,244 | 55,173 |
| `github/github-mcp-server` | 100,915 | 48,794 |
| `gitleaks/gitleaks` | 82,995 | 32,195 |
| `glanceapp/glance` | 80,271 | 26,829 |
| `go-gitea/gitea` | 182,682 | 134,533 |
| `go-gorm/gorm` | 95,181 | 17,838 |
| `go-playground/validator` | 79,636 | 21,176 |
| `gofiber/fiber` | 108,554 | 185,057 |
| `gogs/gogs` | 100,956 | 63,754 |
| `gohugoio/hugo` | 141,117 | 111,104 |
| `grafana/k6` | 106,189 | 85,084 |
| `halfrost/LeetCode-Go` | 122,952 | 30,874 |
| `hashicorp/consul` | 228,639 | 171,151 |
| `hashicorp/terraform` | 188,652 | 296,950 |
| `hashicorp/vault` | 294,031 | 216,648 |
| `helm/helm` | 129,260 | 24,402 |
| `istio/istio` | 260,116 | 205,496 |
| `jesseduffield/lazygit` | 86,415 | 50,360 |
| `juanfont/headscale` | 118,057 | 121,743 |
| `junegunn/fzf` | 78,551 | 29,030 |
| `k3s-io/k3s` | 291,451 | 163,676 |
| `kubernetes/kubernetes` | 482,939 | 529,705 |
| `kubernetes/minikube` | 151,818 | 93,665 |
| `labstack/echo` | 79,882 | 31,048 |
| `micro-editor/micro` | 80,998 | 29,030 |
| `moby/moby` | 201,206 | 259,707 |
| `multica-ai/multica` | 128,440 | 108,780 |
| `nektos/act` | 104,489 | 46,633 |
| `ollama/ollama` | 94,525 | 115,333 |
| `opentofu/opentofu` | 182,047 | 268,052 |
| `projectdiscovery/nuclei` | 227,205 | 136,253 |
| `prometheus/prometheus` | 162,939 | 141,281 |
| `rclone/rclone` | 168,714 | 236,196 |
| `restic/restic` | 105,779 | 24,504 |
| `router-for-me/CLIProxyAPI` | 149,914 | 199,680 |
| `schollz/croc` | 95,007 | 58,153 |
| `spf13/cobra` | 93,839 | 22,917 |
| `spf13/viper` | 105,308 | 17,603 |
| `tailscale/tailscale` | 236,093 | 154,399 |
| `traefik/traefik` | 242,657 | 239,995 |
| `usememos/memos` | 113,521 | 68,956 |
| `v2fly/v2ray-core` | 109,220 | 90,378 |
| `v2ray/v2ray-core` | 86,354 | 47,217 |
| `vxcontrol/pentagi` | 121,231 | 88,668 |
| `wagoodman/dive` | 89,631 | 15,831 |
| `zeromicro/go-zero` | 125,901 | 77,097 |

## Every item: same findings

| Item | golangci-lint | vxc |
|---|---|---|
| `FiloSottile/mkcert` | 1 of 1 | 1 of 1 |
| `JuliusBrussee/caveman` | 1 of 1 | 1 of 1 |
| `SagerNet/sing-box` | 1 of 1 | 1 of 1 |
| `Tencent/WeKnora` | 1 of 1 | 0 of 1 |
| `The-Vibe-Company/quivr` | 1 of 1 | 1 of 1 |
| `Wei-Shaw/sub2api` | 1 of 1 | 1 of 1 |
| `XIU2/CloudflareSpeedTest` | 1 of 1 | 1 of 1 |
| `XTLS/Xray-core` | 1 of 1 | 1 of 1 |
| `abiosoft/colima` | 1 of 1 | 1 of 1 |
| `alibaba/open-code-review` | 1 of 1 | 1 of 1 |
| `aquasecurity/trivy` | 1 of 1 | 1 of 1 |
| `authelia/authelia` | 1 of 1 | 1 of 1 |
| `avelino/awesome-go` | 1 of 1 | 1 of 1 |
| `beego/beego` | 1 of 1 | 1 of 1 |
| `caddyserver/caddy` | 1 of 1 | 1 of 1 |
| `charmbracelet/bubbletea` | 1 of 1 | 1 of 1 |
| `cli/cli` | 1 of 1 | 1 of 1 |
| `danielmiessler/Fabric` | 1 of 1 | 1 of 1 |
| `derailed/k9s` | 1 of 1 | 1 of 1 |
| `docker/compose` | 1 of 1 | 1 of 1 |
| `etcd-io/etcd` | 1 of 1 | 1 of 1 |
| `ethereum/go-ethereum` | 1 of 1 | 1 of 1 |
| `evanw/esbuild` | 1 of 1 | 1 of 1 |
| `gin-gonic/gin` | 1 of 1 | 1 of 1 |
| `github/github-mcp-server` | 1 of 1 | 1 of 1 |
| `gitleaks/gitleaks` | 1 of 1 | 1 of 1 |
| `glanceapp/glance` | 1 of 1 | 1 of 1 |
| `go-gitea/gitea` | 1 of 1 | 1 of 1 |
| `go-gorm/gorm` | 1 of 1 | 1 of 1 |
| `go-playground/validator` | 1 of 1 | 1 of 1 |
| `gofiber/fiber` | 1 of 1 | 1 of 1 |
| `gogs/gogs` | 1 of 1 | 1 of 1 |
| `gohugoio/hugo` | 1 of 1 | 1 of 1 |
| `grafana/k6` | 1 of 1 | 1 of 1 |
| `halfrost/LeetCode-Go` | 1 of 1 | 1 of 1 |
| `hashicorp/consul` | 1 of 1 | 1 of 1 |
| `hashicorp/terraform` | 1 of 1 | 1 of 1 |
| `hashicorp/vault` | 1 of 1 | 1 of 1 |
| `helm/helm` | 1 of 1 | 1 of 1 |
| `istio/istio` | 1 of 1 | 1 of 1 |
| `jesseduffield/lazygit` | 1 of 1 | 1 of 1 |
| `juanfont/headscale` | 1 of 1 | 1 of 1 |
| `junegunn/fzf` | 1 of 1 | 1 of 1 |
| `k3s-io/k3s` | 1 of 1 | 1 of 1 |
| `kubernetes/kubernetes` | 1 of 1 | 1 of 1 |
| `kubernetes/minikube` | 1 of 1 | 1 of 1 |
| `labstack/echo` | 1 of 1 | 1 of 1 |
| `micro-editor/micro` | 1 of 1 | 1 of 1 |
| `moby/moby` | 1 of 1 | 1 of 1 |
| `multica-ai/multica` | 1 of 1 | 1 of 1 |
| `nektos/act` | 1 of 1 | 1 of 1 |
| `ollama/ollama` | 1 of 1 | 1 of 1 |
| `opentofu/opentofu` | 1 of 1 | 1 of 1 |
| `projectdiscovery/nuclei` | 1 of 1 | 1 of 1 |
| `prometheus/prometheus` | 1 of 1 | 1 of 1 |
| `rclone/rclone` | 1 of 1 | 1 of 1 |
| `restic/restic` | 1 of 1 | 1 of 1 |
| `router-for-me/CLIProxyAPI` | 1 of 1 | 1 of 1 |
| `schollz/croc` | 1 of 1 | 1 of 1 |
| `spf13/cobra` | 1 of 1 | 1 of 1 |
| `spf13/viper` | 1 of 1 | 1 of 1 |
| `tailscale/tailscale` | 1 of 1 | 1 of 1 |
| `traefik/traefik` | 1 of 1 | 1 of 1 |
| `usememos/memos` | 1 of 1 | 1 of 1 |
| `v2fly/v2ray-core` | 1 of 1 | 1 of 1 |
| `v2ray/v2ray-core` | 1 of 1 | 1 of 1 |
| `vxcontrol/pentagi` | 1 of 1 | 1 of 1 |
| `wagoodman/dive` | 1 of 1 | 1 of 1 |
| `zeromicro/go-zero` | 1 of 1 | 1 of 1 |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| golangci | https://raw.githubusercontent.com/versatile-labs/acceptance/a4135fde342fcf33b283e1034efb40edf97a124f/baselines/golangci-lint-v2.16.0/go1.27.5/top100-2026-11-28/timings/51501216091.jsonl | `89c4fcb4fe52110421ee830fd2f64fd052516da4c7429a76e1d05a9ed621dead` |
| vxc | https://raw.githubusercontent.com/versatile-labs/acceptance/a4135fde342fcf33b283e1034efb40edf97a124f/results/vxc-eca62ad3/go1.27.5/top100-2026-11-28/runs/51501216091/bench-records.jsonl | `e2b74d7dc89beb17d8aa572293f1eb635c29ea143a63d4c8c94eac71e66b3bc9` |
| script | https://raw.githubusercontent.com/versatile-labs/acceptance/a4135fde342fcf33b283e1034efb40edf97a124f/scripts/vxaccept/bench.sh | `7ec00f208f0bbf15abd864606aa7ae14a0b64169a54b9caea287b67933f76cc7` |
| changes | https://raw.githubusercontent.com/versatile-sh/vxc/eca62ad35e3dd7a0a3c2796123058d33f0f75b1e/CHANGELOG.md | `09b93896fa74a427b8e99a80965aad8b60be74de976914fac27eb915d020da5d` |
