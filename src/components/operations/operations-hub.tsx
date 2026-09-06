"use client";

import { useCallback, useEffect, useMemo, useState } from "react";
import { CalendarClock, CheckCircle2, ChevronRight, CircleDot, ListChecks, Loader2, PlayCircle, RotateCw, ShieldCheck, TimerOff } from "lucide-react";
import { Modal } from "@/components/ui/modal";
import { useAccount } from "@/components/account/account-provider";
import { useI18n } from "@/i18n/provider";
import { api, ApiClientError, type ApiProcessRun } from "@/lib/api-client";
import { useEditorStore } from "@/store/editor-store";

type Props = { onClose: () => void; onSignIn: () => void };

export function OperationsHub({ onClose, onSignIn }: Props) {
  const { t, locale } = useI18n();
  const account = useAccount();
  const currentProcessId = useEditorStore((state) => state.currentProcessId);
  const [runs, setRuns] = useState<ApiProcessRun[]>([]);
  const [selected, setSelected] = useState<ApiProcessRun | null>(null);
  const [loading, setLoading] = useState(false);
  const [acting, setActing] = useState(false);
  const [error, setError] = useState("");
  const [dueAt, setDueAt] = useState("");
  const [note, setNote] = useState("");
  const canAct = account.session?.workspace.role !== "viewer";

  const refresh = useCallback(async () => {
    if (!account.session) return;
    setLoading(true);
    setError("");
    try {
      const result = await api.listRuns(account.session.workspace.id);
      setRuns(result.runs);
      if (selected) {
        const fresh = result.runs.find((item) => item.id === selected.id);
        if (fresh) setSelected((await api.getRun(fresh.id)).run);
      }
    } catch (requestError) {
      setError(requestError instanceof ApiClientError ? requestError.code : "request_failed");
    } finally { setLoading(false); }
  }, [account.session, selected]);

  useEffect(() => { void refresh(); }, [account.session]); // eslint-disable-line react-hooks/exhaustive-deps

  const openRun = async (run: ApiProcessRun) => {
    setLoading(true); setError("");
    try { setSelected((await api.getRun(run.id)).run); }
    catch (requestError) { setError(requestError instanceof ApiClientError ? requestError.code : "request_failed"); }
    finally { setLoading(false); }
  };

  const start = async () => {
    if (!currentProcessId) return;
    setActing(true); setError("");
    try {
      const result = await api.startRun(currentProcessId, dueAt ? new Date(dueAt).toISOString() : null);
      setSelected((await api.getRun(result.run.id)).run);
      setDueAt("");
      await refreshList();
    } catch (requestError) { setError(requestError instanceof ApiClientError ? requestError.code : "request_failed"); }
    finally { setActing(false); }
  };

  const refreshList = async () => {
    if (!account.session) return;
    const result = await api.listRuns(account.session.workspace.id);
    setRuns(result.runs);
  };

  const act = async (branch?: "yes" | "no", cancel = false) => {
    if (!selected) return;
    setActing(true); setError("");
    try {
      const result = cancel ? await api.cancelRun(selected.id, note) : await api.advanceRun(selected.id, { branch, note });
      setSelected(result.run); setNote(""); await refreshList();
    } catch (requestError) { setError(requestError instanceof ApiClientError ? requestError.code : "request_failed"); }
    finally { setActing(false); }
  };

  const metrics = useMemo(() => {
    const now = Date.now();
    return {
      active: runs.filter((run) => run.status === "active").length,
      done: runs.filter((run) => run.status === "completed").length,
      overdue: runs.filter((run) => run.status === "active" && run.dueAt && new Date(run.dueAt).getTime() < now).length,
    };
  }, [runs]);

  const node = selected?.nodes?.find((item) => item.id === selected.currentNodeId);
  const formatDate = (value: string) => new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short" }).format(new Date(value));
  const statusLabel = (status: ApiProcessRun["status"]) => t(`operations.status.${status}`);

  return <Modal title={t("operations.title")} onClose={onClose} width="max-w-6xl">
    {!account.session ? <div className="p-8 text-center sm:p-12"><ShieldCheck className="mx-auto text-brand" size={34} /><h3 className="mt-4 text-lg font-extrabold">{t("operations.accountTitle")}</h3><p className="mx-auto mt-2 max-w-md text-xs leading-6 text-muted">{t("operations.accountText")}</p><button className="primary-button mt-5" onClick={() => { onClose(); onSignIn(); }}>{t("top.signIn")}</button></div> :
    <div className="operations-layout grid min-h-[560px] grid-cols-[310px_minmax(0,1fr)]">
      <aside className="border-r border-line bg-canvas/60 p-4">
        <div className="grid grid-cols-3 gap-2">
          <Metric icon={CircleDot} value={metrics.active} label={t("operations.active")} tone="text-blue-600" />
          <Metric icon={CheckCircle2} value={metrics.done} label={t("operations.done")} tone="text-emerald-600" />
          <Metric icon={TimerOff} value={metrics.overdue} label={t("operations.overdue")} tone="text-rose-600" />
        </div>
        <div className="mt-4 rounded-xl border border-line bg-surface p-3">
          <div className="text-[10px] font-extrabold uppercase tracking-[.12em] text-muted">{t("operations.newRun")}</div>
          <label className="mt-3 block text-[10px] font-bold">{t("operations.deadline")}<input type="datetime-local" value={dueAt} onChange={(event) => setDueAt(event.target.value)} className="mt-1.5 w-full rounded-lg border border-line bg-canvas px-2.5 py-2 text-[11px]" /></label>
          <button disabled={!currentProcessId || !canAct || acting} onClick={start} className="primary-button mt-3 w-full"><PlayCircle size={15} />{t("operations.start")}</button>
          {!currentProcessId && <p className="mt-2 text-[9px] leading-4 text-muted">{t("operations.openProcess")}</p>}
        </div>
        <div className="mt-4 flex items-center justify-between"><span className="section-label">{t("operations.runs")}</span><button className="icon-button" onClick={() => void refresh()} aria-label={t("operations.refresh")}><RotateCw size={14} /></button></div>
        <div className="mt-2 max-h-[295px] space-y-1 overflow-y-auto pr-1">
          {loading && runs.length === 0 && <div className="flex justify-center py-8 text-muted"><Loader2 className="animate-spin" size={20} /></div>}
          {!loading && runs.length === 0 && <p className="py-8 text-center text-[10px] leading-5 text-muted">{t("operations.empty")}</p>}
          {runs.map((run) => <button key={run.id} onClick={() => void openRun(run)} className={`w-full rounded-xl border p-3 text-left transition ${selected?.id === run.id ? "border-brand bg-brand-soft" : "border-transparent hover:border-line hover:bg-surface"}`}><div className="flex items-start justify-between gap-2"><strong className="truncate text-[11px]">{run.processName}</strong><ChevronRight className="shrink-0 text-muted" size={14} /></div><div className="mt-1.5 flex items-center justify-between text-[9px] text-muted"><span className={`font-bold status-${run.status}`}>{statusLabel(run.status)}</span><span>{formatDate(run.updatedAt)}</span></div>{run.status === "active" && <div className="mt-2 truncate text-[9px] text-ink">{run.currentNodeLabel}</div>}</button>)}
        </div>
      </aside>
      <section className="min-w-0 p-5 sm:p-7">
        {!selected ? <div className="flex h-full min-h-[360px] flex-col items-center justify-center text-center"><ListChecks className="text-brand" size={34} /><h3 className="mt-4 text-base font-extrabold">{t("operations.pickTitle")}</h3><p className="mt-2 max-w-sm text-[11px] leading-5 text-muted">{t("operations.pickText")}</p></div> : <>
          <div className="flex flex-wrap items-start justify-between gap-3"><div><span className={`rounded-full bg-canvas px-2.5 py-1 text-[9px] font-extrabold uppercase status-${selected.status}`}>{statusLabel(selected.status)}</span><h3 className="mt-3 text-xl font-extrabold tracking-tight">{selected.processName}</h3><p className="mt-1 text-[10px] text-muted">{t("operations.startedBy", { name: selected.startedByName })} · {formatDate(selected.startedAt)}</p></div>{selected.dueAt && <div className="rounded-xl border border-line bg-canvas px-3 py-2 text-[10px]"><CalendarClock className="mb-1 text-muted" size={15} />{t("operations.due")}<strong className="ml-1">{formatDate(selected.dueAt)}</strong></div>}</div>
          <div className="mt-6 rounded-2xl border border-line bg-canvas p-5"><div className="section-label">{t("operations.currentStep")}</div><h4 className="mt-2 text-lg font-extrabold">{selected.currentNodeLabel}</h4>{node?.data.description && <p className="mt-2 text-[11px] leading-5 text-muted">{node.data.description}</p>}<div className="mt-3 flex flex-wrap gap-2 text-[10px]"><span className="rounded-lg bg-surface px-2.5 py-1.5">{t("operations.assignee")}: <strong>{selected.currentAssignee || t("operations.unassigned")}</strong></span>{node?.data.duration && <span className="rounded-lg bg-surface px-2.5 py-1.5">{t("operations.duration")}: <strong>{node.data.duration}</strong></span>}</div></div>
          {selected.status === "active" && canAct && <div className="mt-4"><label className="field-label">{t("operations.note")}<textarea rows={2} maxLength={1000} value={note} onChange={(event) => setNote(event.target.value)} className="mt-1.5 w-full resize-none rounded-xl border border-line bg-canvas px-3 py-2.5 text-xs" placeholder={t("operations.notePlaceholder")} /></label><div className="mt-3 flex flex-wrap gap-2">{selected.currentNodeType === "condition" ? <><button disabled={acting} onClick={() => void act("yes")} className="primary-button">{t("node.yes")}</button><button disabled={acting} onClick={() => void act("no")} className="secondary-button">{t("node.no")}</button></> : <button disabled={acting} onClick={() => void act()} className="primary-button"><CheckCircle2 size={14} />{t("operations.completeStep")}</button>}<button disabled={acting} onClick={() => void act(undefined, true)} className="danger-button ml-auto">{t("operations.cancel")}</button></div></div>}
          {!canAct && selected.status === "active" && <p className="mt-4 rounded-xl border border-line bg-canvas p-3 text-[10px] text-muted">{t("operations.viewer")}</p>}
          <div className="mt-6"><div className="section-label">{t("operations.timeline")}</div><div className="mt-3 max-h-[150px] space-y-3 overflow-y-auto">{selected.events?.map((event) => <div key={event.id} className="flex gap-3 text-[10px]"><span className="mt-1 h-2 w-2 shrink-0 rounded-full bg-brand" /><div><strong>{event.nodeLabel || selected.processName}</strong><span className="ml-2 text-muted">{t(`operations.event.${event.eventType}`)}{event.branch ? ` · ${event.branch === "yes" ? t("node.yes") : t("node.no")}` : ""}</span>{event.note && <p className="mt-1 text-muted">{event.note}</p>}<p className="mt-0.5 text-[9px] text-muted">{event.actorName} · {formatDate(event.createdAt)}</p></div></div>)}</div></div>
        </>}
        {error && <p className="mt-4 rounded-lg bg-rose-50 p-3 text-[10px] font-bold text-rose-700 dark:bg-rose-950 dark:text-rose-200">{t(error === "workflow_not_executable" ? "operations.invalid" : "operations.error")}</p>}
      </section>
    </div>}
  </Modal>;
}

function Metric({ icon: Icon, value, label, tone }: { icon: typeof CircleDot; value: number; label: string; tone: string }) {
  return <div className="rounded-xl border border-line bg-surface p-2.5"><Icon className={tone} size={14} /><strong className="mt-2 block text-lg leading-none">{value}</strong><span className="mt-1 block truncate text-[8px] font-bold text-muted">{label}</span></div>;
}
