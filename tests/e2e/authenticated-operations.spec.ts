import { expect, test } from "@playwright/test";

test("authenticated workflow becomes a completed operational run", async ({ page }) => {
  const stamp = Date.now();
  const email = `processcanvas-browser-${stamp}@example.test`;
  const password = "TestPass!2026";

  const registration = await page.request.post("/api/auth/register", { data: { name: "Browser Tester", email, password } });
  expect(registration.ok()).toBeTruthy();
  const session = await registration.json();
  const creation = await page.request.post("/api/processes", { data: {
    workspaceId: session.workspace.id,
    name: `Operational check ${stamp}`,
    nodes: [
      { id: "start", type: "start", position: { x: 0, y: 0 }, data: { label: "Начало", description: "", assignee: "Операционный менеджер", duration: "" } },
      { id: "end", type: "end", position: { x: 220, y: 0 }, data: { label: "Готово", description: "", assignee: "", duration: "" } },
    ],
    edges: [{ id: "edge", source: "start", target: "end" }],
  } });
  expect(creation.ok()).toBeTruthy();
  const created = await creation.json();

  await page.addInitScript(({ processId }) => {
    window.localStorage.setItem("processcanvas:current-server-process", processId);
    window.localStorage.setItem("processcanvas:workspace", JSON.stringify({
      version: 3, workflowName: "Operational check", nodes: [], edges: [], locale: "ru", theme: "light",
      introSeen: true, onboardingSeen: true, isDemo: false, tutorialSeen: true, tutorialCompleted: false,
      tutorialActive: false, tutorialStep: 0, tutorialEvents: { edit: false, undo: false, redo: false, autosave: false }, tutorialBackup: null,
    }));
  }, { processId: created.process.id });

  try {
    await page.goto("/");
    await expect(page.getByRole("textbox", { name: "Название процесса" })).toHaveValue(`Operational check ${stamp}`);
    await page.getByRole("button", { name: "Работа", exact: true }).first().click();
    await expect(page.getByRole("dialog")).toContainText("Рабочие процессы");
    await page.getByRole("button", { name: "Начать рабочий запуск" }).click();
    await expect(page.getByRole("dialog")).toContainText("Начало");
    await page.getByRole("button", { name: "Завершить шаг" }).click();
    await expect(page.getByText("Завершён", { exact: true }).first()).toBeVisible();
    await expect(page.getByRole("dialog")).toContainText("Процесс завершён");
  } finally {
    await page.request.delete(`/api/processes/${created.process.id}`);
    await page.request.post("/api/auth/logout", { data: {} });
  }
});
