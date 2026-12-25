import { expect, test, type Page } from "@playwright/test";
import { gzipSync } from "node:zlib";

// The runner (scripts/ui-e2e.sh) starts Dex with this static user.
const EMAIL = "admin@example.com";
const PASSWORD = "password";
const ADMIN_GROUP = "TERRAKUBE_ADMIN";
const DEV_TOKEN = process.env.TERRAKUBE_AUTH_TOKEN ?? "dev-token";

const suffix = Date.now().toString(36);
const orgName = `uiE2E${suffix}`;
const projectName = `project${suffix}`;
const workspaceName = `ws${suffix}`;

async function signIn(page: Page) {
  await page.goto("/");
  await page.getByRole("button", { name: /sign in/i }).click();
  await page.getByLabel(/email/i).fill(EMAIL);
  await page.getByLabel(/password/i).fill(PASSWORD);
  await page.getByRole("button", { name: /login/i }).click();
  // The empty organization list shows its own create action; a populated one
  // shows it in the toolbar. Upstream and the console word them differently.
  await expect(
    page.getByRole("button", { name: /(new|create)( a new)? organization/i }).first(),
  ).toBeVisible();
}

function tarGz(): Buffer {
  const name = Buffer.from("main.tf");
  const content = Buffer.from('resource "terraform_data" "example" {}\n');
  const header = Buffer.alloc(512);
  name.copy(header, 0);
  header.write("0000644\0", 100, "ascii");
  header.write("0000000\0", 108, "ascii");
  header.write("0000000\0", 116, "ascii");
  header.write(content.length.toString(8).padStart(11, "0") + "\0", 124, "ascii");
  header.write("00000000000\0", 136, "ascii");
  header.write("        ", 148, "ascii");
  header.write("0", 156, "ascii");
  header.write("ustar\0", 257, "ascii");
  header.write("00", 263, "ascii");
  let sum = 0;
  for (const byte of header) sum += byte;
  header.write(sum.toString(8).padStart(6, "0") + "\0 ", 148, "ascii");
  const pad = Buffer.alloc((512 - (content.length % 512)) % 512);
  return gzipSync(Buffer.concat([header, content, pad, Buffer.alloc(1024)]));
}

// The journey is one organization's story, so the steps share state and run in
// order within this test. It runs against both the upstream build and the
// console while the cutover is in progress, so a selector may accept the two
// labels or field ids.
let orgId: string;
let workspaceId: string;

test("browser journey: organization, project, workspace, variable, live run", async ({ page, request }) => {
  await test.step("sign in through Dex", async () => {
    await signIn(page);
  });

  await test.step("create an organization and give its owner a team", async () => {
    await page
      .getByRole("button", { name: /(new|create)( a new)? organization/i })
      .first()
      .click();
    await page.locator("#create-org_name, #organization-name").fill(orgName);
    await page.getByRole("button", { name: "Create organization" }).last().click();
    await expect(page).toHaveURL(/\/organizations\/[0-9a-f-]{36}(?:\/settings\/teams)?$/);
    orgId = page.url().match(/organizations\/([^/]+)/)![1];

    await page.goto(`/organizations/${orgId}/settings/teams`);
    await page.getByText(/^(New|Create) team$/).first().click();
    await page.locator("#team_name, #team-name").fill(ADMIN_GROUP);
    if (await page.getByRole("radio").count()) {
      await page.getByRole("radio").first().check();
    } else {
      await page
        .locator(".ant-form-item")
        .filter({ has: page.locator("label", { hasText: /^Role$/ }) })
        .locator(".ant-select")
        .click();
      await page.getByTitle("Admin").last().click();
    }
    await page.getByRole("button", { name: "Create team" }).last().click();
    await expect(page.getByText(/Team created/).first()).toBeVisible();
  });

  await test.step("an organization with no projects shows its empty state", async () => {
    await page.goto(`/organizations/${orgId}/projects`);
    await expect(
      page.getByText(/You have not created any projects yet|No projects yet/),
    ).toBeVisible();
  });

  await test.step("create a project through the form", async () => {
    await page.getByRole("button", { name: "New project" }).first().click();
    await page.locator("#project-name, #name").fill(projectName);
    await page.getByRole("button", { name: /^Create( project)?$/ }).last().click();
    await expect(page.getByText(/Project created/).first()).toBeVisible();
    await expect(page.getByText(projectName).first()).toBeVisible();
  });

  await test.step("create a CLI-driven workspace assigned to the project", async () => {
    await page.goto(`/organizations/${orgId}/workspaces/create`);
    await page.getByText("Terraform", { exact: true }).first().click();
    await page.getByText("CLI-driven workflow", { exact: true }).click();
    await page.locator("#create-workspace_name").fill(workspaceName);
    await page.locator("#create-workspace_project").click();
    await page.getByTitle(projectName).click();
    const version = page.locator("#create-workspace-version");
    if (await version.count()) await version.fill("1.9.0");
    await page.getByRole("button", { name: /^Create workspace$/i }).last().click();
    await expect(page).toHaveURL(/\/workspaces\/[0-9a-f-]+$/);
    workspaceId = page.url().match(/workspaces\/([^/]+)$/)![1];
    await expect(page.getByText(workspaceName).first()).toBeVisible();
    await expect(page.getByText(/1\.9\.0/).first()).toBeVisible();
  });

  await test.step("variables start empty and a new one is saved", async () => {
    await page.goto(`/organizations/${orgId}/workspaces/${workspaceId}/variables`);
    await expect(
      page.getByText(/No variables yet|No environment variables defined yet/),
    ).toBeVisible();
    await page.getByRole("button", { name: /(new|add) variable/i }).first().click();
    await page.locator("#variable-key, #create-org_key").fill("E2E_KEY");
    await page.locator("#variable-value, #create-org_value").fill("e2e-value");
    await page.getByRole("button", { name: /^(Create|Save) variable$/ }).last().click();
    await expect(page.getByText(/Variable created/).first()).toBeVisible();
    await expect(page.getByRole("cell", { name: "E2E_KEY" })).toBeVisible();
  });

  const runNumber = await test.step("queue a run from the CLI API", async () => {
    const auth = { Authorization: `Bearer ${DEV_TOKEN}` };
    const created = await request.post(`/remote/tfe/v2/workspaces/${workspaceId}/configuration-versions`, {
      headers: auth,
      data: { data: { type: "configuration-versions", attributes: { speculative: false, "auto-queue-runs": false } } },
    });
    expect(created.ok()).toBeTruthy();
    const configuration = await created.json();

    // The upload URL carries its own signed ticket and is absolute.
    const upload = await request.put(configuration.data.attributes["upload-url"], {
      headers: { ...auth, "Content-Type": "application/gzip" },
      data: tarGz(),
    });
    expect(upload.ok()).toBeTruthy();

    const run = await request.post("/remote/tfe/v2/runs", {
      headers: auth,
      data: {
        data: {
          type: "runs",
          attributes: { "is-destroy": false, "auto-apply": true, refresh: true },
          relationships: {
            workspace: { data: { type: "workspaces", id: workspaceId } },
            "configuration-version": { data: { type: "configuration-versions", id: configuration.data.id } },
          },
        },
      },
    });
    expect(run.status()).toBe(201);
    return (await run.json()).data.id.replace("run-", "");
  });

  await test.step("the run streams its live log, then serves the archived one", async () => {
    await page.goto(`/organizations/${orgId}/workspaces/${workspaceId}/runs/${runNumber}`);
    const planTab = page.getByRole("tab", { name: /Terraform Plan/ });
    if (await planTab.count()) await planTab.click();
    const logLine = (text: string) =>
      page.locator(".log-viewport-line, [role='log']").filter({ hasText: text });

    await expect(logLine("e2e-plan-starting plan")).toBeVisible({ timeout: 90_000 });
    // A reload mid-run replays what was already written and keeps following.
    await page.reload();
    await expect(logLine("e2e-plan-starting plan")).toBeVisible({ timeout: 30_000 });
    // Still running: the live view must not already show the final line.
    await expect(logLine("e2e-plan-finished plan")).toHaveCount(0);
    // Afterwards the UI reads the archived log with the signed-in user's token.
    await expect(logLine("e2e-plan-finished plan")).toBeVisible({ timeout: 120_000 });
  });

  await test.step("a duplicate workspace name shows the failure", async () => {
    await page.goto(`/organizations/${orgId}/workspaces/create`);
    await page.getByText("Terraform", { exact: true }).first().click();
    await page.getByText("CLI-driven workflow", { exact: true }).click();
    await page.locator("#create-workspace_name").fill(workspaceName);
    await page.locator("#create-workspace_project").click();
    await page.getByTitle(projectName).click();
    const version = page.locator("#create-workspace-version");
    if (await version.count()) await version.fill("1.9.0");
    await page.getByRole("button", { name: /^Create workspace$/i }).last().click();
    await expect(page.getByText(/already exists|Conflict/i).first()).toBeVisible();
  });
});
