# vxc on 69 Go repositories, after one small edit

**The idea.** Add one line to a repository that both linters have just checked, and compare what they find and how long they take the second time.

**Question.** After a small edit, does vxc check the repository again in less time than golangci-lint and report the same problems?

## How this test is built

|  |  |
|---|---|
| **Test** | Go linting |
| **Jobs** | 69 of the 100 Go repositories with the most stars (list of 28 November 2026), each at a fixed commit. Left out before the first run: 24 whose code does not compile completely on the test machine, 6 with a configuration for version 1 of golangci-lint, and one that fails in both linters. Seven repositories that began as copies of each other, such as Terraform and OpenTofu, count as three |
| **Runs** | 3 per linter and repository, each on another rented machine: a full check, then one added line in one file, then the run that counts; golangci-lint goes first in two runs and vxc in one |
| **Agent** | none: the linters run directly |
| **Model** | none |
| **What counts as quality** | The same findings as golangci-lint in all three runs of a repository: file, line, column, linter and text, and the same exit code. golangci-lint is the reference, so it counts as right. |
| **Who judges** | GNU time and the memory counter of Linux; a program compares the two lists of findings |
| **What keeps the sides apart** | the same machine of GitHub Actions with 4 processors, 16 GB of memory and Ubuntu 26.04, the same files, the same Go and the same configuration for both; each linter has its own caches, filled only by its own earlier runs; packages are downloaded before, and nothing is downloaded during a run |
| **Who measured** | the makers of vxc, who also make this benchmark; it recomputes the statistics from the raw runs. To repeat the test with one repository on your own Linux machine, install Go, git, jq, yq 4, Python 3 and GNU time, clone github.com/versatile-labs/acceptance, check out its commit a4135fde and run these two commands there: scripts/vxaccept/tools.sh versatile-labs/acceptance vxaccept-eca62ad3 tools; TOOLS=tools TAG=vxaccept-eca62ad3 OUT=out WORK_ROOT=work taskset -c 0-3 scripts/vxaccept/bench-pair.sh spf13/cobra 1 tools |
| **Measured without an interest in the result** | **no**: measured by the project of the tool |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Published, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | We make vxc, and we measured it ourselves. An earlier check of the same versions on all 100 repositories found equal lists of findings in 89, other build errors in 9 and nothing to compare in 2; these 11 are among the 31 left out here. So the score for quality is favourable and says little about other code. Here one repository gave unequal lists. In Tencent/WeKnora up to 30 of the 5,253 lines have two findings, and each linter shows one of them. vxc showed the same ones in every run; golangci-lint changed its choice from run to run and never agreed fully with vxc. Nobody checked whether the findings are useful. Each repository was edited in one place only; an edit in a package that many others import can take longer. The machines are rented: the same golangci-lint, run twice on one of them, took 3.03 s and 4.27 s in gohugoio/hugo, 41% longer. Which linter went first changed the result by less than half a point. Memory is the peak of all processes of a linter together with the files that Linux keeps for them; for the largest process alone it is 58.2% lower. In 4 of the 69 repositories vxc needs more memory, up to 50.9% more in opentofu/opentofu. The tested commit eca62ad3 differs from release 0.6.1 only in four Portuguese pages of the documentation. Version tested: vxc 0.6.1 against golangci-lint 2.16.0. The newest releases on 24 December 2026 are vxc 0.6.1 and golangci-lint 2.16.0. |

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
| golangci-lint (the reference) | same findings: 69 of 69 (100.0%, interval 94.7% to 100.0%) | 491,840 | the reference | 1,475,600 | the reference | 65,496,391 | the reference |
| vxc | same findings: 68 of 69 (98.6%, interval 92.2% to 99.7%) | 151,990 | -69.3% (-73.3% to -65.3%) | 442,680 | -74.4% (-78.1% to -70.7%) | 27,191,181 | -56.8% (-62.6% to -50.8%) |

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

**Thesis.** vxc checks a repository again sooner than golangci-lint after a small edit.

**Verdict: faster in most examples, and quality held.**

**Quality first**

- same findings: 68 of 69 (98.6%, interval 92.2% to 99.7%), against 69 of 69 (100.0%, interval 94.7% to 100.0%); difference -1.4 points, 95% interval -7.8 to +4.0: held

**Evidence for the thesis**

- quality, same findings: held
- time in ms: typically -69.3%; 95% interval: -73.3% to -65.3%
- better in 65 items, worse in 0, equal in 0; a fair coin would split 65 items at least this unevenly with probability < 0.0001
- processor time in ms: -74.4% (-78.1% to -70.7%), faster
- peak memory in KiB: -56.8% (-62.6% to -50.8%), less memory

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on time in ms: solid**

- remove any single item: same verdict in 65 of 65 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 in 10,000 random draws, which agrees
- ask all 1 questions of this test at once: the coin test becomes < 0.0001

**What would change the answer on time in ms:** an interval that reaches 0% (it now ends at -65.3%).

**What this test could have seen on time in ms:** a real change of -28.3% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| vxc vs golangci-lint | same findings | 69 of 69 (100.0%, interval 94.7% to 100.0%) | 68 of 69 (98.6%, interval 92.2% to 99.7%) | -1.4 points, 95% interval -7.8 to +4.0 | 0 / 1 / 68 | 1.0000 | **held** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| vxc vs golangci-lint | time in ms | 491,840 | 151,990 | -69.1% | -66.5% | -69.3% | -73.3% to -65.3% | 65 / 0 / 0 | < 0.0001 | 0 | faster |
| vxc vs golangci-lint | processor time in ms | 1,475,600 | 442,680 | -70.0% | -69.6% | -74.4% | -78.1% to -70.7% | 65 / 0 / 0 | < 0.0001 | 0 | faster |
| vxc vs golangci-lint | peak memory in KiB | 65,496,391 | 27,191,181 | -58.5% | -52.9% | -56.8% | -62.6% to -50.8% | 63 / 2 / 0 | < 0.0001 | 0 | less memory |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Published claims, recomputed

| Claim | Published | Recomputed | Matches | Published in |
|---|---|---|---|---|
| vxc vs golangci-lint, time in ms, median_change_pct | -64.29 | -66.5 | yes | bench-own-config.md of the same run in versatile-labs/acceptance: golangci-lint takes 2.80 times as long as vxc, the median of 68 repositories, run by run, without the one with unequal lists; it counts every repository, and here projects with a common origin count once |
| vxc vs golangci-lint, processor time in ms, median_change_pct | -67.95 | -69.6 | yes | bench-own-config.md of the same run in versatile-labs/acceptance: golangci-lint uses 3.12 times the processor time of vxc, the median of 68 repositories, run by run, without the one with unequal lists; it counts every repository, and here projects with a common origin count once |
| vxc vs golangci-lint, peak memory in KiB, median_change_pct | -51.22 | -52.9 | yes | bench-own-config.md of the same run in versatile-labs/acceptance: golangci-lint uses 2.05 times the memory of vxc, the median of 68 repositories, run by run, without the one with unequal lists; it counts every repository, and here projects with a common origin count once |

## Every item: time in ms

| Item | golangci-lint | vxc |
|---|---|---|
| `FiloSottile/mkcert` | 340 | 70 |
| `JuliusBrussee/caveman` | 1,260 | 890 |
| `SagerNet/sing-box` | 2,050 | 760 |
| `Tencent/WeKnora` | 31,930 | 2,170 |
| `The-Vibe-Company/quivr` | 1,160 | 640 |
| `Wei-Shaw/sub2api` | 82,230 | 19,090 |
| `XIU2/CloudflareSpeedTest` | 410 | 110 |
| `XTLS/Xray-core` | 3,420 | 1,910 |
| `abiosoft/colima` | 1,070 | 330 |
| `alibaba/open-code-review` | 2,120 | 1,150 |
| `aquasecurity/trivy` | 13,790 | 1,770 |
| `authelia/authelia` | 14,290 | 6,040 |
| `avelino/awesome-go` | 410 | 140 |
| `beego/beego` | 770 | 290 |
| `caddyserver/caddy` | 7,520 | 3,210 |
| `charmbracelet/bubbletea` | 1,290 | 180 |
| `cli/cli` | 3,620 | 620 |
| `danielmiessler/Fabric` | 2,210 | 1,110 |
| `derailed/k9s` | 3,510 | 1,740 |
| `docker/compose` | 6,920 | 2,520 |
| `etcd-io/etcd` | 570 | 280 |
| `ethereum/go-ethereum` | 4,480 | 1,180 |
| `evanw/esbuild` | 770 | 200 |
| `gin-gonic/gin` | 3,890 | 720 |
| `github/github-mcp-server` | 1,360 | 440 |
| `gitleaks/gitleaks` | 800 | 220 |
| `glanceapp/glance` | 640 | 260 |
| `go-gitea/gitea` | 2,750 | 1,480 |
| `go-gorm/gorm` | 1,520 | 580 |
| `go-playground/validator` | 3,090 | 710 |
| `gofiber/fiber` | 20,910 | 12,200 |
| `gogs/gogs` | 4,830 | 2,150 |
| `gohugoio/hugo` | 2,230 | 1,100 |
| `grafana/k6` | 1,650 | 1,070 |
| `halfrost/LeetCode-Go` | 770 | 190 |
| `hashicorp/consul` | 3,670 | 1,760 |
| `hashicorp/terraform` | 3,450 | 1,700 |
| `hashicorp/vault` | 25,760 | 6,880 |
| `helm/helm` | 6,010 | 1,270 |
| `istio/istio` | 4,820 | 2,440 |
| `jesseduffield/lazygit` | 11,540 | 3,240 |
| `juanfont/headscale` | 1,980 | 920 |
| `junegunn/fzf` | 3,650 | 680 |
| `k3s-io/k3s` | 5,870 | 1,940 |
| `kubernetes/kubernetes` | 18,520 | 8,370 |
| `kubernetes/minikube` | 6,950 | 960 |
| `labstack/echo` | 3,000 | 630 |
| `micro-editor/micro` | 1,040 | 430 |
| `moby/moby` | 15,360 | 6,050 |
| `multica-ai/multica` | 44,170 | 15,740 |
| `nektos/act` | 830 | 270 |
| `ollama/ollama` | 14,210 | 1,070 |
| `opentofu/opentofu` | 2,070 | 1,200 |
| `projectdiscovery/nuclei` | 5,350 | 2,400 |
| `prometheus/prometheus` | 8,260 | 1,620 |
| `rclone/rclone` | 8,290 | 1,770 |
| `restic/restic` | 3,230 | 870 |
| `router-for-me/CLIProxyAPI` | 23,610 | 10,410 |
| `schollz/croc` | 800 | 380 |
| `spf13/cobra` | 1,360 | 310 |
| `spf13/viper` | 2,590 | 280 |
| `tailscale/tailscale` | 2,830 | 1,610 |
| `traefik/traefik` | 6,800 | 1,520 |
| `usememos/memos` | 9,550 | 3,200 |
| `v2fly/v2ray-core` | 2,430 | 1,620 |
| `v2ray/v2ray-core` | 1,440 | 770 |
| `vxcontrol/pentagi` | 8,600 | 890 |
| `wagoodman/dive` | 990 | 220 |
| `zeromicro/go-zero` | 2,230 | 1,050 |

## Every item: processor time in ms

| Item | golangci-lint | vxc |
|---|---|---|
| `FiloSottile/mkcert` | 720 | 140 |
| `JuliusBrussee/caveman` | 3,580 | 1,990 |
| `SagerNet/sing-box` | 6,170 | 1,570 |
| `Tencent/WeKnora` | 88,930 | 4,570 |
| `The-Vibe-Company/quivr` | 3,280 | 1,230 |
| `Wei-Shaw/sub2api` | 166,630 | 55,480 |
| `XIU2/CloudflareSpeedTest` | 1,020 | 210 |
| `XTLS/Xray-core` | 11,120 | 6,240 |
| `abiosoft/colima` | 2,960 | 900 |
| `alibaba/open-code-review` | 6,450 | 2,740 |
| `aquasecurity/trivy` | 46,260 | 3,760 |
| `authelia/authelia` | 51,680 | 20,970 |
| `avelino/awesome-go` | 1,030 | 280 |
| `beego/beego` | 2,070 | 600 |
| `caddyserver/caddy` | 24,140 | 8,640 |
| `charmbracelet/bubbletea` | 2,820 | 440 |
| `cli/cli` | 12,690 | 1,440 |
| `danielmiessler/Fabric` | 7,320 | 3,150 |
| `derailed/k9s` | 9,930 | 3,740 |
| `docker/compose` | 13,640 | 5,640 |
| `etcd-io/etcd` | 1,590 | 510 |
| `ethereum/go-ethereum` | 15,460 | 2,600 |
| `evanw/esbuild` | 1,840 | 370 |
| `gin-gonic/gin` | 10,850 | 1,800 |
| `github/github-mcp-server` | 2,790 | 850 |
| `gitleaks/gitleaks` | 2,220 | 430 |
| `glanceapp/glance` | 1,610 | 630 |
| `go-gitea/gitea` | 6,900 | 3,050 |
| `go-gorm/gorm` | 4,620 | 1,870 |
| `go-playground/validator` | 10,280 | 2,560 |
| `gofiber/fiber` | 76,520 | 41,750 |
| `gogs/gogs` | 15,820 | 5,670 |
| `gohugoio/hugo` | 5,210 | 2,350 |
| `grafana/k6` | 5,310 | 2,370 |
| `halfrost/LeetCode-Go` | 1,870 | 370 |
| `hashicorp/consul` | 11,930 | 4,010 |
| `hashicorp/terraform` | 10,410 | 3,340 |
| `hashicorp/vault` | 91,870 | 21,290 |
| `helm/helm` | 19,310 | 3,430 |
| `istio/istio` | 12,560 | 5,050 |
| `jesseduffield/lazygit` | 42,050 | 11,130 |
| `juanfont/headscale` | 5,180 | 2,150 |
| `junegunn/fzf` | 11,940 | 1,760 |
| `k3s-io/k3s` | 16,600 | 3,920 |
| `kubernetes/kubernetes` | 57,410 | 26,870 |
| `kubernetes/minikube` | 23,230 | 1,930 |
| `labstack/echo` | 8,710 | 1,800 |
| `micro-editor/micro` | 2,660 | 1,100 |
| `moby/moby` | 52,910 | 19,970 |
| `multica-ai/multica` | 127,090 | 50,240 |
| `nektos/act` | 2,010 | 600 |
| `ollama/ollama` | 53,000 | 2,680 |
| `opentofu/opentofu` | 6,160 | 2,680 |
| `projectdiscovery/nuclei` | 16,370 | 5,920 |
| `prometheus/prometheus` | 27,490 | 3,700 |
| `rclone/rclone` | 29,160 | 4,420 |
| `restic/restic` | 9,870 | 2,240 |
| `router-for-me/CLIProxyAPI` | 83,350 | 39,010 |
| `schollz/croc` | 2,290 | 850 |
| `spf13/cobra` | 4,040 | 880 |
| `spf13/viper` | 6,610 | 780 |
| `tailscale/tailscale` | 6,890 | 3,500 |
| `traefik/traefik` | 23,000 | 3,500 |
| `usememos/memos` | 32,340 | 11,190 |
| `v2fly/v2ray-core` | 8,140 | 5,050 |
| `v2ray/v2ray-core` | 4,130 | 2,230 |
| `vxcontrol/pentagi` | 31,810 | 1,960 |
| `wagoodman/dive` | 2,800 | 420 |
| `zeromicro/go-zero` | 6,950 | 2,170 |

## Every item: peak memory in KiB

| Item | golangci-lint | vxc |
|---|---|---|
| `FiloSottile/mkcert` | 88,013 | 29,737 |
| `JuliusBrussee/caveman` | 112,609 | 107,571 |
| `SagerNet/sing-box` | 556,636 | 139,561 |
| `Tencent/WeKnora` | 4,231,332 | 392,980 |
| `The-Vibe-Company/quivr` | 251,576 | 147,620 |
| `Wei-Shaw/sub2api` | 6,369,198 | 3,357,635 |
| `XIU2/CloudflareSpeedTest` | 91,249 | 37,356 |
| `XTLS/Xray-core` | 502,026 | 328,356 |
| `abiosoft/colima` | 165,550 | 76,677 |
| `alibaba/open-code-review` | 513,597 | 282,184 |
| `aquasecurity/trivy` | 1,981,215 | 393,318 |
| `authelia/authelia` | 1,332,613 | 975,974 |
| `avelino/awesome-go` | 104,243 | 49,080 |
| `beego/beego` | 118,610 | 66,949 |
| `caddyserver/caddy` | 759,951 | 462,428 |
| `charmbracelet/bubbletea` | 147,251 | 70,840 |
| `cli/cli` | 546,017 | 124,160 |
| `danielmiessler/Fabric` | 699,658 | 329,923 |
| `derailed/k9s` | 1,143,132 | 350,147 |
| `docker/compose` | 989,440 | 366,295 |
| `etcd-io/etcd` | 127,334 | 68,383 |
| `ethereum/go-ethereum` | 628,777 | 212,255 |
| `evanw/esbuild` | 128,778 | 56,064 |
| `gin-gonic/gin` | 496,640 | 196,649 |
| `github/github-mcp-server` | 136,100 | 121,088 |
| `gitleaks/gitleaks` | 187,177 | 68,669 |
| `glanceapp/glance` | 202,957 | 112,394 |
| `go-gitea/gitea` | 185,733 | 267,469 |
| `go-gorm/gorm` | 273,684 | 191,222 |
| `go-playground/validator` | 412,058 | 180,541 |
| `gofiber/fiber` | 2,135,245 | 1,621,432 |
| `gogs/gogs` | 1,095,045 | 600,832 |
| `gohugoio/hugo` | 438,897 | 240,435 |
| `grafana/k6` | 527,176 | 163,727 |
| `halfrost/LeetCode-Go` | 121,836 | 52,204 |
| `hashicorp/consul` | 519,086 | 343,316 |
| `hashicorp/terraform` | 689,490 | 359,537 |
| `hashicorp/vault` | 4,106,076 | 1,860,628 |
| `helm/helm` | 1,469,532 | 425,892 |
| `istio/istio` | 530,688 | 340,183 |
| `jesseduffield/lazygit` | 1,230,459 | 383,549 |
| `juanfont/headscale` | 152,402 | 202,281 |
| `junegunn/fzf` | 498,985 | 168,765 |
| `k3s-io/k3s` | 1,425,029 | 392,325 |
| `kubernetes/kubernetes` | 4,517,540 | 881,336 |
| `kubernetes/minikube` | 1,008,118 | 198,400 |
| `labstack/echo` | 387,103 | 191,928 |
| `micro-editor/micro` | 209,388 | 110,162 |
| `moby/moby` | 1,736,120 | 1,029,007 |
| `multica-ai/multica` | 3,218,063 | 1,572,291 |
| `nektos/act` | 112,916 | 82,360 |
| `ollama/ollama` | 1,183,109 | 113,285 |
| `opentofu/opentofu` | 186,604 | 281,600 |
| `projectdiscovery/nuclei` | 1,279,519 | 651,366 |
| `prometheus/prometheus` | 1,265,981 | 471,962 |
| `rclone/rclone` | 1,039,544 | 264,786 |
| `restic/restic` | 462,787 | 198,543 |
| `router-for-me/CLIProxyAPI` | 2,387,323 | 1,654,815 |
| `schollz/croc` | 156,570 | 111,299 |
| `spf13/cobra` | 198,779 | 133,048 |
| `spf13/viper` | 258,304 | 113,879 |
| `tailscale/tailscale` | 299,796 | 362,537 |
| `traefik/traefik` | 2,699,039 | 454,472 |
| `usememos/memos` | 1,240,607 | 654,664 |
| `v2fly/v2ray-core` | 486,154 | 352,256 |
| `v2ray/v2ray-core` | 273,295 | 157,665 |
| `vxcontrol/pentagi` | 1,500,795 | 139,940 |
| `wagoodman/dive` | 253,952 | 78,285 |
| `zeromicro/go-zero` | 711,885 | 212,664 |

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
