# End-to-end tests

Browser scenarios (Playwright, Chromium) against the whole system in Kind ([§12 Development process](../../docs/architecture/README.md#12-development-process)). They talk to the system only through the browser and the public API, never to a service or a database directly.

A pnpm project of its own, outside the web workspace. JavaScript only, with the type check of ADR [0018](../../docs/architecture/adr/0018-javascript-type-check-in-ci.md).

## Run

The system must be running ([`deploy/kind/README.md`](../../deploy/kind/README.md)). From the repository root:

```sh
task kind:up && task kind:deploy   # when the system is not running yet
task e2e:install                   # once, and after an update of Playwright
task e2e
```

`task e2e` deploys nothing. It checks that `http://merch.localhost:8080` answers and stops with a message when it does not. An answer of 503, which Envoy gives for a few seconds after the first deployment, is retried for up to 30 seconds. The tests know only the public URL, so they also run against the [compose stack](../../deploy/compose/README.md) with the services started from the host; Kind is the environment they are meant for.

Arguments after `--` go to Playwright:

| Command                | What it shows                                                                |
| ---------------------- | ---------------------------------------------------------------------------- |
| `task e2e -- --ui`     | The Playwright window: the steps, with the page before and after each action |
| `task e2e -- --headed` | The scenario in a Chromium window, at full speed                             |
| `task e2e -- --debug`  | A Chromium window and the inspector, which runs one action at a time         |

## Tasks

| Task                       | What it does                                                                                                         |
| -------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| `task e2e`                 | Runs the scenario                                                                                                    |
| `task e2e:install`         | Runs the two tasks below                                                                                             |
| `task e2e:install:deps`    | Installs the npm packages; enough for `task e2e:lint`                                                                |
| `task e2e:install:browser` | Downloads Chromium into `~/.cache/ms-playwright/`                                                                    |
| `task e2e:lint`            | ESLint, the Prettier check and the type check; needs neither the system nor the browser. Part of `task check` and CI |
| `task e2e:fmt`             | Formats the files with Prettier                                                                                      |

## Read the report

Every run writes an HTML report to the gitignored `playwright-report/`. A failed test has its steps, a screenshot and a trace there: a recording of the page, the network and the console for every action. Open it from this directory:

```sh
pnpm exec playwright show-report
```

The next run replaces the report.

## In CI

The workflow [`e2e`](../../.github/workflows/e2e.yml) runs the same tasks on a new Kind cluster in GitHub Actions; when it runs is in [§12](../../docs/architecture/README.md#12-development-process). A failed run has two artifacts at the bottom of its summary page, kept for 7 days:

- `playwright-report`, when the scenario ran. Unpack it and open it with `pnpm exec playwright show-report <directory>`.
- `cluster-logs`, when the cluster was created: the list and the description of the pods, the cluster events and the log of every pod.

## Add steps

[`purchase.spec.js`](purchase.spec.js) is one growing purchase scenario; which phase adds what is in [§13](../../docs/architecture/README.md#13-implementation-phases).

- Add a `test.step` to the scenario, not a new test. The name of the step says what the user achieves.
- Put the elements and actions of a page into its page object in [`pages/`](pages/); keep the assertions in the scenario.
- Find elements by role and text, as a user does, not by `data-testid` or CSS classes.
- Do not depend on the number or the names of the demo products, or on a clean database: the scenario must pass again on the same cluster.
- Wait with an assertion on the page, for example `await expect(locator).toBeVisible()`. A fixed sleep fails the lint, and there are no retries.
- Put `await` before every call of a page object method too, for example `await home.open()`. The lint reports a missing `await` on assertions, steps and the actions of Playwright, such as `click`, but not on our own methods.
