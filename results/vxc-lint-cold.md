# vxc on 69 Go repositories, with nothing cached

**The idea.** Let both linters check the same repository on the same machine, and compare what they find before how long they take.

**Question.** Does vxc report the same problems as golangci-lint in less time when nothing is cached yet, as on a new build machine?

## How this test is built

|  |  |
|---|---|
| **Test** | Go linting |
| **Jobs** | 69 of the 100 Go repositories with the most stars (list of 28 November 2026), each at a fixed commit. Left out before the first run: 24 whose code does not compile completely on the test machine, 6 with a configuration for version 1 of golangci-lint, and one that fails in both linters. Seven repositories that began as copies of each other, such as Terraform and OpenTofu, count as three |
| **Runs** | 3 per linter and repository, each on another rented machine; both linters run one after the other on the same machine, golangci-lint first in two runs and vxc first in one |
| **Agent** | none: the linters run directly |
| **Model** | none |
| **What counts as quality** | The same findings as golangci-lint in all three runs of a repository: file, line, column, linter and text, and the same exit code. golangci-lint is the reference, so it counts as right. |
| **Who judges** | GNU time and the memory counter of Linux; a program compares the two lists of findings |
| **What keeps the sides apart** | the same machine of GitHub Actions with 4 processors, 16 GB of memory and Ubuntu 26.04, the same files, the same Go and the same configuration for both; each linter has its own caches, empty at the start; packages are downloaded before, and nothing is downloaded during a run |
| **Who measured** | the makers of vxc, who also make this benchmark; it recomputes the statistics from the raw runs. To repeat the test with one repository on your own Linux machine, install Go, git, jq, yq 4, Python 3 and GNU time, clone github.com/versatile-labs/acceptance, check out its commit a4135fde and run these two commands there: scripts/vxaccept/tools.sh versatile-labs/acceptance vxaccept-eca62ad3 tools; TOOLS=tools TAG=vxaccept-eca62ad3 OUT=out WORK_ROOT=work taskset -c 0-3 scripts/vxaccept/bench-pair.sh spf13/cobra 1 tools |
| **Measured without an interest in the result** | **no**: measured by the project of the tool |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Published, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | We make vxc, and we measured it ourselves. An earlier check of the same versions on all 100 repositories found equal lists of findings in 89, other build errors in 9 and nothing to compare in 2; these 11 are among the 31 left out here. So the score for quality is favourable and says little about other code. Here one repository gave unequal lists. In Tencent/WeKnora up to 30 of the 5,253 lines have two findings, and each linter shows one of them. vxc showed the same ones in every run; golangci-lint changed its choice from run to run and agreed in one of three with vxc. Nobody checked whether the findings are useful. The machines are rented: the same vxc, run twice on one of them, took 1.85 s and 2.83 s in spf13/cobra, 53% longer. Which linter went first changed the result by less than one point. Memory is the peak of all processes of a linter together with the files that Linux keeps for them; for the largest process alone it is 62.4% lower. In 0 of the 69 repositories vxc needs more memory; the closest is grafana/k6 with 6.4% less. The tested commit eca62ad3 differs from release 0.6.1 only in four Portuguese pages of the documentation. Version tested: vxc 0.6.1 against golangci-lint 2.16.0. The newest releases on 24 December 2026 are vxc 0.6.1 and golangci-lint 2.16.0. |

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
| golangci-lint (the reference) | same findings: 69 of 69 (100.0%, interval 94.7% to 100.0%) | 10,482,210 | the reference | 39,023,450 | the reference | 290,832,340 | the reference |
| vxc | same findings: 68 of 69 (98.6%, interval 92.2% to 99.7%) | 1,440,340 | -85.6% (-87.9% to -82.5%) | 4,351,390 | -87.6% (-89.4% to -85.1%) | 64,699,010 | -74.8% (-78.1% to -70.9%) |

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

**Thesis.** vxc checks a repository sooner than golangci-lint when nothing is cached.

**Verdict: faster in most examples, and quality held.**

**Quality first**

- same findings: 68 of 69 (98.6%, interval 92.2% to 99.7%), against 69 of 69 (100.0%, interval 94.7% to 100.0%); difference -1.4 points, 95% interval -7.8 to +4.0: held

**Evidence for the thesis**

- quality, same findings: held
- time in ms: typically -85.6%; 95% interval: -87.9% to -82.5%
- better in 65 items, worse in 0, equal in 0; a fair coin would split 65 items at least this unevenly with probability < 0.0001
- processor time in ms: -87.6% (-89.4% to -85.1%), faster
- peak memory in KiB: -74.8% (-78.1% to -70.9%), less memory

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on time in ms: solid**

- remove any single item: same verdict in 65 of 65 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 in 10,000 random draws, which agrees
- ask all 1 questions of this test at once: the coin test becomes < 0.0001

**What would change the answer on time in ms:** an interval that reaches 0% (it now ends at -82.5%).

**What this test could have seen on time in ms:** a real change of -28.5% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| vxc vs golangci-lint | same findings | 69 of 69 (100.0%, interval 94.7% to 100.0%) | 68 of 69 (98.6%, interval 92.2% to 99.7%) | -1.4 points, 95% interval -7.8 to +4.0 | 0 / 1 / 68 | 1.0000 | **held** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| vxc vs golangci-lint | time in ms | 10,482,210 | 1,440,340 | -86.3% | -86.9% | -85.6% | -87.9% to -82.5% | 65 / 0 / 0 | < 0.0001 | 0 | faster |
| vxc vs golangci-lint | processor time in ms | 39,023,450 | 4,351,390 | -88.8% | -88.1% | -87.6% | -89.4% to -85.1% | 65 / 0 / 0 | < 0.0001 | 0 | faster |
| vxc vs golangci-lint | peak memory in KiB | 290,832,340 | 64,699,010 | -77.8% | -75.2% | -74.8% | -78.1% to -70.9% | 65 / 0 / 0 | < 0.0001 | 0 | less memory |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Published claims, recomputed

| Claim | Published | Recomputed | Matches | Published in |
|---|---|---|---|---|
| vxc vs golangci-lint, time in ms, median_change_pct | -86.72 | -86.9 | yes | bench-own-config.md of the same run in versatile-labs/acceptance: golangci-lint takes 7.53 times as long as vxc, the median of 68 repositories, run by run, without the one with unequal lists |
| vxc vs golangci-lint, processor time in ms, median_change_pct | -88.28 | -88.1 | yes | bench-own-config.md of the same run in versatile-labs/acceptance: golangci-lint uses 8.53 times the processor time of vxc, the median of 68 repositories, run by run, without the one with unequal lists |
| vxc vs golangci-lint, peak memory in KiB, median_change_pct | -74.75 | -75.2 | yes | bench-own-config.md of the same run in versatile-labs/acceptance: golangci-lint uses 3.96 times the memory of vxc, the median of 68 repositories, run by run, without the one with unequal lists |

## Every item: time in ms

| Item | golangci-lint | vxc |
|---|---|---|
| `FiloSottile/mkcert` | 9,240 | 1,570 |
| `JuliusBrussee/caveman` | 83,220 | 51,740 |
| `SagerNet/sing-box` | 119,530 | 33,290 |
| `Tencent/WeKnora` | 339,170 | 72,650 |
| `The-Vibe-Company/quivr` | 68,220 | 7,330 |
| `Wei-Shaw/sub2api` | 252,220 | 33,900 |
| `XIU2/CloudflareSpeedTest` | 14,300 | 2,260 |
| `XTLS/Xray-core` | 53,730 | 39,300 |
| `abiosoft/colima` | 20,560 | 2,780 |
| `alibaba/open-code-review` | 69,650 | 6,540 |
| `aquasecurity/trivy` | 276,590 | 43,140 |
| `authelia/authelia` | 185,770 | 55,390 |
| `avelino/awesome-go` | 17,590 | 2,340 |
| `beego/beego` | 77,680 | 40,260 |
| `caddyserver/caddy` | 84,950 | 10,610 |
| `charmbracelet/bubbletea` | 10,040 | 1,770 |
| `cli/cli` | 60,570 | 6,040 |
| `danielmiessler/Fabric` | 140,660 | 37,480 |
| `derailed/k9s` | 190,060 | 29,260 |
| `docker/compose` | 71,600 | 9,040 |
| `etcd-io/etcd` | 40,050 | 4,290 |
| `ethereum/go-ethereum` | 143,280 | 51,500 |
| `evanw/esbuild` | 21,490 | 3,140 |
| `gin-gonic/gin` | 36,180 | 4,110 |
| `github/github-mcp-server` | 55,420 | 7,690 |
| `gitleaks/gitleaks` | 26,070 | 3,690 |
| `glanceapp/glance` | 20,320 | 2,990 |
| `go-gitea/gitea` | 241,650 | 27,980 |
| `go-gorm/gorm` | 39,680 | 29,990 |
| `go-playground/validator` | 13,770 | 1,780 |
| `gofiber/fiber` | 58,110 | 33,830 |
| `gogs/gogs` | 77,180 | 8,490 |
| `gohugoio/hugo` | 836,810 | 20,070 |
| `grafana/k6` | 72,860 | 51,870 |
| `halfrost/LeetCode-Go` | 26,310 | 2,650 |
| `hashicorp/consul` | 297,060 | 25,650 |
| `hashicorp/terraform` | 214,810 | 19,410 |
| `hashicorp/vault` | 374,800 | 31,920 |
| `helm/helm` | 122,950 | 10,440 |
| `istio/istio` | 619,790 | 24,550 |
| `jesseduffield/lazygit` | 64,700 | 7,850 |
| `juanfont/headscale` | 179,830 | 20,150 |
| `junegunn/fzf` | 16,060 | 11,480 |
| `k3s-io/k3s` | 344,180 | 48,000 |
| `kubernetes/kubernetes` | 638,930 | 35,330 |
| `kubernetes/minikube` | 148,320 | 15,830 |
| `labstack/echo` | 20,240 | 2,780 |
| `micro-editor/micro` | 20,770 | 3,070 |
| `moby/moby` | 197,520 | 25,930 |
| `multica-ai/multica` | 226,180 | 23,750 |
| `nektos/act` | 30,600 | 3,820 |
| `ollama/ollama` | 129,450 | 59,580 |
| `opentofu/opentofu` | 214,370 | 18,310 |
| `projectdiscovery/nuclei` | 245,950 | 51,110 |
| `prometheus/prometheus` | 277,070 | 20,490 |
| `rclone/rclone` | 158,870 | 21,390 |
| `restic/restic` | 91,920 | 7,760 |
| `router-for-me/CLIProxyAPI` | 134,920 | 16,730 |
| `schollz/croc` | 102,500 | 4,640 |
| `spf13/cobra` | 9,520 | 1,470 |
| `spf13/viper` | 19,790 | 2,600 |
| `tailscale/tailscale` | 427,760 | 14,690 |
| `traefik/traefik` | 719,890 | 28,620 |
| `usememos/memos` | 157,320 | 13,390 |
| `v2fly/v2ray-core` | 58,800 | 45,960 |
| `v2ray/v2ray-core` | 28,100 | 17,590 |
| `vxcontrol/pentagi` | 154,160 | 49,990 |
| `wagoodman/dive` | 37,850 | 4,290 |
| `zeromicro/go-zero` | 142,700 | 11,010 |

## Every item: processor time in ms

| Item | golangci-lint | vxc |
|---|---|---|
| `FiloSottile/mkcert` | 27,710 | 4,560 |
| `JuliusBrussee/caveman` | 309,540 | 159,410 |
| `SagerNet/sing-box` | 449,690 | 118,690 |
| `Tencent/WeKnora` | 1,258,350 | 220,400 |
| `The-Vibe-Company/quivr` | 256,350 | 26,680 |
| `Wei-Shaw/sub2api` | 781,250 | 110,100 |
| `XIU2/CloudflareSpeedTest` | 42,890 | 5,820 |
| `XTLS/Xray-core` | 200,130 | 146,480 |
| `abiosoft/colima` | 69,600 | 8,970 |
| `alibaba/open-code-review` | 257,400 | 21,260 |
| `aquasecurity/trivy` | 1,057,100 | 146,250 |
| `authelia/authelia` | 636,620 | 103,610 |
| `avelino/awesome-go` | 56,430 | 7,290 |
| `beego/beego` | 230,180 | 60,340 |
| `caddyserver/caddy` | 321,470 | 36,900 |
| `charmbracelet/bubbletea` | 30,660 | 4,400 |
| `cli/cli` | 226,200 | 19,710 |
| `danielmiessler/Fabric` | 489,920 | 58,090 |
| `derailed/k9s` | 723,680 | 96,280 |
| `docker/compose` | 239,170 | 25,070 |
| `etcd-io/etcd` | 138,030 | 13,780 |
| `ethereum/go-ethereum` | 545,400 | 156,460 |
| `evanw/esbuild` | 77,300 | 10,570 |
| `gin-gonic/gin` | 121,770 | 11,870 |
| `github/github-mcp-server` | 194,870 | 23,140 |
| `gitleaks/gitleaks` | 87,920 | 10,510 |
| `glanceapp/glance` | 63,840 | 9,410 |
| `go-gitea/gitea` | 927,440 | 101,130 |
| `go-gorm/gorm` | 69,780 | 33,960 |
| `go-playground/validator` | 47,470 | 5,590 |
| `gofiber/fiber` | 218,400 | 119,050 |
| `gogs/gogs` | 291,120 | 31,530 |
| `gohugoio/hugo` | 3,276,760 | 69,040 |
| `grafana/k6` | 273,220 | 192,700 |
| `halfrost/LeetCode-Go` | 94,840 | 9,570 |
| `hashicorp/consul` | 1,151,320 | 92,000 |
| `hashicorp/terraform` | 818,820 | 65,380 |
| `hashicorp/vault` | 1,441,670 | 98,720 |
| `helm/helm` | 470,550 | 37,620 |
| `istio/istio` | 2,400,100 | 86,010 |
| `jesseduffield/lazygit` | 239,250 | 25,540 |
| `juanfont/headscale` | 689,260 | 73,050 |
| `junegunn/fzf` | 55,430 | 35,850 |
| `k3s-io/k3s` | 1,327,270 | 131,110 |
| `kubernetes/kubernetes` | 2,484,120 | 126,640 |
| `kubernetes/minikube` | 565,230 | 56,300 |
| `labstack/echo` | 67,590 | 8,420 |
| `micro-editor/micro` | 71,980 | 10,550 |
| `moby/moby` | 751,100 | 95,720 |
| `multica-ai/multica` | 817,700 | 77,870 |
| `nektos/act` | 113,450 | 13,830 |
| `ollama/ollama` | 488,680 | 136,940 |
| `opentofu/opentofu` | 825,760 | 64,660 |
| `projectdiscovery/nuclei` | 933,610 | 98,140 |
| `prometheus/prometheus` | 1,057,700 | 68,650 |
| `rclone/rclone` | 607,000 | 74,150 |
| `restic/restic` | 348,910 | 28,740 |
| `router-for-me/CLIProxyAPI` | 510,770 | 59,560 |
| `schollz/croc` | 398,230 | 16,860 |
| `spf13/cobra` | 30,530 | 4,330 |
| `spf13/viper` | 63,630 | 8,360 |
| `tailscale/tailscale` | 1,665,240 | 52,090 |
| `traefik/traefik` | 2,386,960 | 104,670 |
| `usememos/memos` | 605,360 | 48,040 |
| `v2fly/v2ray-core` | 222,720 | 174,270 |
| `v2ray/v2ray-core` | 102,020 | 61,010 |
| `vxcontrol/pentagi` | 532,730 | 84,810 |
| `wagoodman/dive` | 141,630 | 14,370 |
| `zeromicro/go-zero` | 544,630 | 38,510 |

## Every item: peak memory in KiB

| Item | golangci-lint | vxc |
|---|---|---|
| `FiloSottile/mkcert` | 465,285 | 181,627 |
| `JuliusBrussee/caveman` | 2,918,707 | 2,227,343 |
| `SagerNet/sing-box` | 4,222,095 | 1,486,971 |
| `Tencent/WeKnora` | 9,806,991 | 2,196,111 |
| `The-Vibe-Company/quivr` | 2,235,300 | 622,346 |
| `Wei-Shaw/sub2api` | 9,084,047 | 3,360,911 |
| `XIU2/CloudflareSpeedTest` | 521,861 | 193,423 |
| `XTLS/Xray-core` | 1,827,215 | 1,427,599 |
| `abiosoft/colima` | 615,680 | 201,257 |
| `alibaba/open-code-review` | 2,866,074 | 566,374 |
| `aquasecurity/trivy` | 9,636,403 | 1,550,428 |
| `authelia/authelia` | 4,483,840 | 1,537,300 |
| `avelino/awesome-go` | 598,292 | 205,742 |
| `beego/beego` | 2,121,882 | 501,156 |
| `caddyserver/caddy` | 2,275,277 | 484,393 |
| `charmbracelet/bubbletea` | 417,669 | 157,563 |
| `cli/cli` | 2,190,500 | 373,524 |
| `danielmiessler/Fabric` | 5,424,118 | 725,043 |
| `derailed/k9s` | 6,169,303 | 1,470,382 |
| `docker/compose` | 1,943,142 | 395,540 |
| `etcd-io/etcd` | 1,270,702 | 285,368 |
| `ethereum/go-ethereum` | 3,602,616 | 894,689 |
| `evanw/esbuild` | 818,452 | 335,268 |
| `gin-gonic/gin` | 1,762,263 | 290,888 |
| `github/github-mcp-server` | 2,806,139 | 887,736 |
| `gitleaks/gitleaks` | 867,748 | 369,388 |
| `glanceapp/glance` | 868,280 | 368,015 |
| `go-gitea/gitea` | 7,598,418 | 1,430,415 |
| `go-gorm/gorm` | 789,740 | 502,241 |
| `go-playground/validator` | 723,149 | 214,456 |
| `gofiber/fiber` | 3,417,252 | 1,711,800 |
| `gogs/gogs` | 2,695,895 | 1,321,288 |
| `gohugoio/hugo` | 14,802,698 | 882,985 |
| `grafana/k6` | 2,355,128 | 2,204,672 |
| `halfrost/LeetCode-Go` | 1,057,894 | 219,935 |
| `hashicorp/consul` | 9,005,814 | 1,418,527 |
| `hashicorp/terraform` | 7,055,657 | 1,285,100 |
| `hashicorp/vault` | 10,313,585 | 2,607,729 |
| `helm/helm` | 4,331,694 | 638,607 |
| `istio/istio` | 13,260,605 | 1,004,739 |
| `jesseduffield/lazygit` | 1,982,863 | 399,596 |
| `juanfont/headscale` | 4,600,422 | 1,279,324 |
| `junegunn/fzf` | 652,145 | 610,212 |
| `k3s-io/k3s` | 11,308,104 | 1,086,444 |
| `kubernetes/kubernetes` | 12,886,661 | 1,862,738 |
| `kubernetes/minikube` | 4,656,302 | 719,462 |
| `labstack/echo` | 741,294 | 274,555 |
| `micro-editor/micro` | 731,996 | 327,465 |
| `moby/moby` | 4,747,162 | 959,887 |
| `multica-ai/multica` | 6,169,313 | 1,720,289 |
| `nektos/act` | 1,256,509 | 422,820 |
| `ollama/ollama` | 2,818,417 | 794,132 |
| `opentofu/opentofu` | 5,730,970 | 934,984 |
| `projectdiscovery/nuclei` | 6,464,963 | 1,532,314 |
| `prometheus/prometheus` | 9,784,576 | 1,095,670 |
| `rclone/rclone` | 4,423,188 | 692,388 |
| `restic/restic` | 2,304,758 | 399,903 |
| `router-for-me/CLIProxyAPI` | 4,471,767 | 1,707,827 |
| `schollz/croc` | 4,344,791 | 456,294 |
| `spf13/cobra` | 520,079 | 208,783 |
| `spf13/viper` | 683,274 | 198,943 |
| `tailscale/tailscale` | 12,202,619 | 1,117,706 |
| `traefik/traefik` | 11,230,249 | 1,315,441 |
| `usememos/memos` | 5,520,681 | 1,352,960 |
| `v2fly/v2ray-core` | 2,240,594 | 1,741,619 |
| `v2ray/v2ray-core` | 904,878 | 796,385 |
| `vxcontrol/pentagi` | 3,390,853 | 993,587 |
| `wagoodman/dive` | 1,164,001 | 282,440 |
| `zeromicro/go-zero` | 3,671,501 | 675,963 |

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
