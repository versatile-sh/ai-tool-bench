# yek 0.26.0 packing a folder for an agent

**The idea.** Give an agent a whole folder at once, with a packer or with one shell command.

**Question.** Is a repository packer smaller than printing the same files with a path header, and does it keep every file and definition?

## How this test is built

|  |  |
|---|---|
| **Test** | Repository packing |
| **Jobs** | 27 folders of Django without subfolders |
| **Runs** | 3 per item and side; one different byte stops the case |
| **Agent** | none: the tool runs directly, so no model can blur the result |
| **Model** | none |
| **What counts as quality** | Files and lines still visible. The order the packer gives to files is not judged. |
| **Who judges** | a program: it looks for every file name and every line of twelve characters or more |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Every folder under django/ with no subfolder, at least three tracked files and 3,000 to 25,000 characters of text, translations left out. Django is unrelated to the packer. Folders of one Django app are one family. Checked: the name of each file and every line of twelve characters or more. The control was added after the first run of the packer. No agent hook calls yek by itself: someone has to run it. yek also orders files by importance and splits large output; neither is measured. Run with --no-config and no other option. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| cat-files (the reference) | information still visible: 4,819 of 4,819 (100.0%) | 66,927 | the reference | 66,386 | the reference | 309,053 | the reference |
| cat-squeeze | information still visible: 4,819 of 4,819 (100.0%) | 66,921 | 0.0% (0.0% to 0.0%) | 66,382 | 0.0% (0.0% to 0.0%) | 308,851 | -0.1% (-0.1% to 0.0%) |
| yek | information still visible: 4,819 of 4,819 (100.0%) | 66,514 | -1.2% (-6.3% to -0.5%) | 66,176 | -0.6% (-3.1% to -0.2%) | 308,471 | -0.4% (-3.0% to -0.1%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has, and each change is against the reference, cat-files. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

### yek vs cat-files

**Thesis.** The packer makes a folder smaller than printing its files and leaves no file or definition out.

**Verdict: shorter text in most examples, and quality held.**

**Quality first**

- information still visible: 4,819 of 4,819 (100.0%), against 4,819 of 4,819 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -1.2%; 95% interval: -6.3% to -0.5%
- better in 17 items, worse in 0, equal in 0; a fair coin would split 17 items at least this unevenly with probability < 0.0001
- same exit code as the original in 27 of 27
- tokens_cl100k: -0.6% (-3.1% to -0.2%), shorter text
- bytes: -0.4% (-3.0% to -0.1%), shorter text

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 17 of 17 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability < 0.0001 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 2 questions of this test at once: the coin test becomes < 0.0001

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -0.5%).

**What this test could have seen on tokens:** a real change of -2.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 questions at once.

### yek vs cat-squeeze

**Thesis.** The packer is smaller than printing the files with repeated blank lines squeezed.

**Verdict: shorter text in most examples, and quality held.**

**Quality first**

- information still visible: 4,819 of 4,819 (100.0%), against 4,819 of 4,819 (100.0%); difference 0.0 points, everything counted: held

**Evidence for the thesis**

- quality, information still visible: held
- tokens: typically -1.1%; 95% interval: -6.4% to -0.5%
- better in 17 items, worse in 0, equal in 0; a fair coin would split 17 items at least this unevenly with probability < 0.0001
- same exit code as the original in 27 of 27
- tokens_cl100k: -0.6% (-3.0% to -0.2%), shorter text
- bytes: -0.3% (-2.4% to -0.1%), shorter text

**Evidence against it, or that weakens it**

- none found

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 17 of 17 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability < 0.0001 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 2 questions of this test at once: the coin test becomes < 0.0001

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -0.5%).

**What this test could have seen on tokens:** a real change of -2.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| yek vs cat-files | information still visible | 4,819 of 4,819 (100.0%) | 4,819 of 4,819 (100.0%) | 0.0 points, everything counted | 0 / 0 / 4,819 | everything counted | **held** |
| yek vs cat-squeeze | information still visible | 4,819 of 4,819 (100.0%) | 4,819 of 4,819 (100.0%) | 0.0 points, everything counted | 0 / 0 / 4,819 | everything counted | **held** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| yek vs cat-files | tokens | 66,927 | 66,514 | -0.6% | -0.4% | -1.2% | -6.3% to -0.5% | 17 / 0 / 0 | < 0.0001 | 0 | shorter text |
| yek vs cat-files | tokens_cl100k | 66,386 | 66,176 | -0.3% | -0.2% | -0.6% | -3.1% to -0.2% | 17 / 0 / 0 | < 0.0001 | 0 | shorter text |
| yek vs cat-files | bytes | 309,053 | 308,471 | -0.2% | -0.1% | -0.4% | -3.0% to -0.1% | 17 / 0 / 0 | < 0.0001 | 0 | shorter text |
| yek vs cat-squeeze | tokens | 66,921 | 66,514 | -0.6% | -0.4% | -1.1% | -6.4% to -0.5% | 17 / 0 / 0 | < 0.0001 | 0 | shorter text |
| yek vs cat-squeeze | tokens_cl100k | 66,382 | 66,176 | -0.3% | -0.2% | -0.6% | -3.0% to -0.2% | 17 / 0 / 0 | < 0.0001 | 0 | shorter text |
| yek vs cat-squeeze | bytes | 308,851 | 308,471 | -0.1% | -0.1% | -0.3% | -2.4% to -0.1% | 15 / 2 / 0 | 0.0023 | 0 | shorter text |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: tokens

| Item | cat-files | cat-squeeze | yek | cat-files: facts | cat-squeeze: facts | yek: facts |
|---|---|---|---|---|---|---|
| `conf-project_template-project_name` | [1,099](evidence/yek-packer/conf-project_template-project_name.cat-files.txt) | [1,098](evidence/yek-packer/conf-project_template-project_name.cat-squeeze.txt) | [1,088](evidence/yek-packer/conf-project_template-project_name.yek.txt) | 98 of 98 | 98 of 98 | 98 of 98 |
| `contrib-admin-migrations` | [631](evidence/yek-packer/contrib-admin-migrations.cat-files.txt) | [631](evidence/yek-packer/contrib-admin-migrations.cat-squeeze.txt) | [623](evidence/yek-packer/contrib-admin-migrations.yek.txt) | 59 of 59 | 59 of 59 | 59 of 59 |
| `contrib-admin-templates-admin-widgets` | [1,008](evidence/yek-packer/contrib-admin-templates-admin-widgets.cat-files.txt) | [1,008](evidence/yek-packer/contrib-admin-templates-admin-widgets.cat-squeeze.txt) | [991](evidence/yek-packer/contrib-admin-templates-admin-widgets.yek.txt) | 56 of 56 | 56 of 56 | 56 of 56 |
| `contrib-admin-templates-registration` | [2,162](evidence/yek-packer/contrib-admin-templates-registration.cat-files.txt) | [2,162](evidence/yek-packer/contrib-admin-templates-registration.cat-squeeze.txt) | [2,147](evidence/yek-packer/contrib-admin-templates-registration.yek.txt) | 88 of 88 | 88 of 88 | 88 of 88 |
| `contrib-admindocs-templates-admin_doc` | [4,053](evidence/yek-packer/contrib-admindocs-templates-admin_doc.cat-files.txt) | [4,053](evidence/yek-packer/contrib-admindocs-templates-admin_doc.cat-squeeze.txt) | [4,034](evidence/yek-packer/contrib-admindocs-templates-admin_doc.yek.txt) | 151 of 151 | 151 of 151 | 151 of 151 |
| `contrib-auth-management-commands` | [2,936](evidence/yek-packer/contrib-auth-management-commands.cat-files.txt) | [2,936](evidence/yek-packer/contrib-auth-management-commands.cat-squeeze.txt) | [2,929](evidence/yek-packer/contrib-auth-management-commands.yek.txt) | 225 of 225 | 225 of 225 | 225 of 225 |
| `contrib-auth-migrations` | [2,791](evidence/yek-packer/contrib-auth-migrations.cat-files.txt) | [2,791](evidence/yek-packer/contrib-auth-migrations.cat-squeeze.txt) | [2,765](evidence/yek-packer/contrib-auth-migrations.yek.txt) | 181 of 181 | 181 of 181 | 181 of 181 |
| `contrib-gis-db-backends-base` | [3,283](evidence/yek-packer/contrib-gis-db-backends-base.cat-files.txt) | [3,283](evidence/yek-packer/contrib-gis-db-backends-base.cat-squeeze.txt) | [3,272](evidence/yek-packer/contrib-gis-db-backends-base.yek.txt) | 297 of 297 | 297 of 297 | 297 of 297 |
| `contrib-gis-db-backends-mysql` | [2,518](evidence/yek-packer/contrib-gis-db-backends-mysql.cat-files.txt) | [2,518](evidence/yek-packer/contrib-gis-db-backends-mysql.cat-squeeze.txt) | [2,505](evidence/yek-packer/contrib-gis-db-backends-mysql.yek.txt) | 224 of 224 | 224 of 224 | 224 of 224 |
| `contrib-gis-db-backends-oracle` | [4,993](evidence/yek-packer/contrib-gis-db-backends-oracle.cat-files.txt) | [4,993](evidence/yek-packer/contrib-gis-db-backends-oracle.cat-squeeze.txt) | [4,976](evidence/yek-packer/contrib-gis-db-backends-oracle.yek.txt) | 402 of 402 | 402 of 402 | 402 of 402 |
| `contrib-gis-forms` | [1,912](evidence/yek-packer/contrib-gis-forms.cat-files.txt) | [1,912](evidence/yek-packer/contrib-gis-forms.cat-squeeze.txt) | [1,906](evidence/yek-packer/contrib-gis-forms.yek.txt) | 173 of 173 | 173 of 173 | 173 of 173 |
| `contrib-gis-management-commands` | [1,427](evidence/yek-packer/contrib-gis-management-commands.cat-files.txt) | [1,427](evidence/yek-packer/contrib-gis-management-commands.cat-squeeze.txt) | [1,420](evidence/yek-packer/contrib-gis-management-commands.yek.txt) | 107 of 107 | 107 of 107 | 107 of 107 |
| `contrib-gis-sitemaps` | [1,114](evidence/yek-packer/contrib-gis-sitemaps.cat-files.txt) | [1,114](evidence/yek-packer/contrib-gis-sitemaps.cat-squeeze.txt) | [1,108](evidence/yek-packer/contrib-gis-sitemaps.yek.txt) | 99 of 99 | 99 of 99 | 99 of 99 |
| `contrib-gis-static-gis-img` | [2,771](evidence/yek-packer/contrib-gis-static-gis-img.cat-files.txt) | [2,771](evidence/yek-packer/contrib-gis-static-gis-img.cat-squeeze.txt) | [2,759](evidence/yek-packer/contrib-gis-static-gis-img.yek.txt) | 12 of 12 | 12 of 12 | 12 of 12 |
| `contrib-messages-storage` | [3,963](evidence/yek-packer/contrib-messages-storage.cat-files.txt) | [3,962](evidence/yek-packer/contrib-messages-storage.cat-squeeze.txt) | [3,953](evidence/yek-packer/contrib-messages-storage.yek.txt) | 324 of 324 | 324 of 324 | 324 of 324 |
| `contrib-postgres-aggregates` | [1,313](evidence/yek-packer/contrib-postgres-aggregates.cat-files.txt) | [1,313](evidence/yek-packer/contrib-postgres-aggregates.cat-squeeze.txt) | [1,305](evidence/yek-packer/contrib-postgres-aggregates.yek.txt) | 117 of 117 | 117 of 117 | 117 of 117 |
| `contrib-postgres-forms` | [2,801](evidence/yek-packer/contrib-postgres-forms.cat-files.txt) | [2,800](evidence/yek-packer/contrib-postgres-forms.cat-squeeze.txt) | [2,793](evidence/yek-packer/contrib-postgres-forms.yek.txt) | 236 of 236 | 236 of 236 | 236 of 236 |
| `contrib-staticfiles-management-commands` | [3,495](evidence/yek-packer/contrib-staticfiles-management-commands.cat-files.txt) | [3,495](evidence/yek-packer/contrib-staticfiles-management-commands.cat-squeeze.txt) | [3,486](evidence/yek-packer/contrib-staticfiles-management-commands.yek.txt) | 286 of 286 | 286 of 286 | 286 of 286 |
| `contrib-syndication` | [1,949](evidence/yek-packer/contrib-syndication.cat-files.txt) | [1,949](evidence/yek-packer/contrib-syndication.cat-squeeze.txt) | [1,942](evidence/yek-packer/contrib-syndication.yek.txt) | 165 of 165 | 165 of 165 | 165 of 165 |
| `core-checks-security` | [3,306](evidence/yek-packer/core-checks-security.cat-files.txt) | [3,305](evidence/yek-packer/core-checks-security.cat-squeeze.txt) | [3,297](evidence/yek-packer/core-checks-security.yek.txt) | 262 of 262 | 262 of 262 | 262 of 262 |
| `core-mail-backends` | [2,533](evidence/yek-packer/core-mail-backends.cat-files.txt) | [2,532](evidence/yek-packer/core-mail-backends.cat-squeeze.txt) | [2,519](evidence/yek-packer/core-mail-backends.yek.txt) | 217 of 217 | 217 of 217 | 217 of 217 |
| `dispatch` | [3,763](evidence/yek-packer/dispatch.cat-files.txt) | [3,763](evidence/yek-packer/dispatch.cat-squeeze.txt) | [3,757](evidence/yek-packer/dispatch.yek.txt) | 255 of 255 | 255 of 255 | 255 of 255 |
| `forms-jinja2-django-forms-widgets` | [1,032](evidence/yek-packer/forms-jinja2-django-forms-widgets.cat-files.txt) | [1,032](evidence/yek-packer/forms-jinja2-django-forms-widgets.cat-squeeze.txt) | [971](evidence/yek-packer/forms-jinja2-django-forms-widgets.yek.txt) | 56 of 56 | 56 of 56 | 56 of 56 |
| `forms-templates-django-forms-widgets` | [1,065](evidence/yek-packer/forms-templates-django-forms-widgets.cat-files.txt) | [1,065](evidence/yek-packer/forms-templates-django-forms-widgets.cat-squeeze.txt) | [1,004](evidence/yek-packer/forms-templates-django-forms-widgets.yek.txt) | 57 of 57 | 57 of 57 | 57 of 57 |
| `template-backends` | [3,021](evidence/yek-packer/template-backends.cat-files.txt) | [3,021](evidence/yek-packer/template-backends.cat-squeeze.txt) | [3,008](evidence/yek-packer/template-backends.yek.txt) | 253 of 253 | 253 of 253 | 253 of 253 |
| `template-loaders` | [1,547](evidence/yek-packer/template-loaders.cat-files.txt) | [1,547](evidence/yek-packer/template-loaders.cat-squeeze.txt) | [1,534](evidence/yek-packer/template-loaders.yek.txt) | 126 of 126 | 126 of 126 | 126 of 126 |
| `views-decorators` | [4,441](evidence/yek-packer/views-decorators.cat-files.txt) | [4,440](evidence/yek-packer/views-decorators.cat-squeeze.txt) | [4,422](evidence/yek-packer/views-decorators.yek.txt) | 293 of 293 | 293 of 293 | 293 of 293 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

## Exact commands

| Item | cat-files | cat-squeeze | yek |
|---|---|---|---|
| `conf-project_template-project_name` | <code>cd django/conf/project_template/project_name &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/conf/project_template/project_name &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/conf/project_template/project_name &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `contrib-admin-migrations` | <code>cd django/contrib/admin/migrations &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/contrib/admin/migrations &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/contrib/admin/migrations &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `contrib-admin-templates-admin-widgets` | <code>cd django/contrib/admin/templates/admin/widgets &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/contrib/admin/templates/admin/widgets &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/contrib/admin/templates/admin/widgets &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `contrib-admin-templates-registration` | <code>cd django/contrib/admin/templates/registration &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/contrib/admin/templates/registration &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/contrib/admin/templates/registration &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `contrib-admindocs-templates-admin_doc` | <code>cd django/contrib/admindocs/templates/admin_doc &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/contrib/admindocs/templates/admin_doc &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/contrib/admindocs/templates/admin_doc &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `contrib-auth-management-commands` | <code>cd django/contrib/auth/management/commands &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/contrib/auth/management/commands &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/contrib/auth/management/commands &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `contrib-auth-migrations` | <code>cd django/contrib/auth/migrations &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/contrib/auth/migrations &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/contrib/auth/migrations &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `contrib-gis-db-backends-base` | <code>cd django/contrib/gis/db/backends/base &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/contrib/gis/db/backends/base &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/contrib/gis/db/backends/base &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `contrib-gis-db-backends-mysql` | <code>cd django/contrib/gis/db/backends/mysql &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/contrib/gis/db/backends/mysql &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/contrib/gis/db/backends/mysql &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `contrib-gis-db-backends-oracle` | <code>cd django/contrib/gis/db/backends/oracle &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/contrib/gis/db/backends/oracle &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/contrib/gis/db/backends/oracle &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `contrib-gis-forms` | <code>cd django/contrib/gis/forms &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/contrib/gis/forms &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/contrib/gis/forms &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `contrib-gis-management-commands` | <code>cd django/contrib/gis/management/commands &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/contrib/gis/management/commands &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/contrib/gis/management/commands &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `contrib-gis-sitemaps` | <code>cd django/contrib/gis/sitemaps &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/contrib/gis/sitemaps &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/contrib/gis/sitemaps &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `contrib-gis-static-gis-img` | <code>cd django/contrib/gis/static/gis/img &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/contrib/gis/static/gis/img &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/contrib/gis/static/gis/img &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `contrib-messages-storage` | <code>cd django/contrib/messages/storage &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/contrib/messages/storage &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/contrib/messages/storage &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `contrib-postgres-aggregates` | <code>cd django/contrib/postgres/aggregates &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/contrib/postgres/aggregates &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/contrib/postgres/aggregates &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `contrib-postgres-forms` | <code>cd django/contrib/postgres/forms &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/contrib/postgres/forms &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/contrib/postgres/forms &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `contrib-staticfiles-management-commands` | <code>cd django/contrib/staticfiles/management/commands &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/contrib/staticfiles/management/commands &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/contrib/staticfiles/management/commands &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `contrib-syndication` | <code>cd django/contrib/syndication &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/contrib/syndication &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/contrib/syndication &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `core-checks-security` | <code>cd django/core/checks/security &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/core/checks/security &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/core/checks/security &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `core-mail-backends` | <code>cd django/core/mail/backends &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/core/mail/backends &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/core/mail/backends &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `dispatch` | <code>cd django/dispatch &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/dispatch &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/dispatch &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `forms-jinja2-django-forms-widgets` | <code>cd django/forms/jinja2/django/forms/widgets &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/forms/jinja2/django/forms/widgets &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/forms/jinja2/django/forms/widgets &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `forms-templates-django-forms-widgets` | <code>cd django/forms/templates/django/forms/widgets &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/forms/templates/django/forms/widgets &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/forms/templates/django/forms/widgets &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `template-backends` | <code>cd django/template/backends &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/template/backends &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/template/backends &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `template-loaders` | <code>cd django/template/loaders &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/template/loaders &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/template/loaders &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |
| `views-decorators` | <code>cd django/views/decorators &amp;&amp; tail -n +1 $(git ls-files)</code> | <code>cd django/views/decorators &amp;&amp; tail -n +1 $(git ls-files) &#124; cat -s</code> | <code>cd django/views/decorators &amp;&amp; $INPUT_YEK/yek-x86_64-unknown-linux-musl/yek --no-config</code> |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| yek | https://github.com/bodo-run/yek/releases/download/v0.26.0/yek-x86_64-unknown-linux-musl.tar.gz | `6529bca1eb65cc47b72e43e6baa8dce67a88cbf98bd8a475af71bb3567d21085` |
| django | https://github.com/django/django | `47fe39af56ecd0ad73b9c7562511015e96b91b80` |
