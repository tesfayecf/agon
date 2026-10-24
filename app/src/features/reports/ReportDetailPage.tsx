import { Fragment, useEffect, useMemo, useState, type ReactElement } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";

import { marked } from "marked";

import { addDays, changedSchedule, deleteReport, describeScheduleWindow, fetchReport, groupSessionsByWeek, type Report } from "./reports.service";
import type { PlannedSession } from "../schedule/schedule.service";
import { PageHeader } from "../../shared/components/PageHeader";
import { Card } from "../../shared/components/Card";
import { Badge } from "../../shared/components/Badge";
import { LoadingState, EmptyState, ErrorState } from "../../shared/components/StateViews";
import { formatDateTime, formatDistance, formatDuration, formatPace } from "../../shared/utils/format";

const formatSessionDay = (date: string): string =>
    new Date(`${date}T00:00:00Z`).toLocaleDateString(undefined, { weekday: "short", day: "numeric", month: "short", timeZone: "UTC" });

const formatShortDate = (date: string): string =>
    new Date(`${date}T00:00:00Z`).toLocaleDateString(undefined, { day: "numeric", month: "short", timeZone: "UTC" });

const INTENSITY_LABELS: Record<string, string> = {
    easy: "Easy",
    moderate: "Moderate",
    hard: "Hard",
    recovery: "Recovery",
};

const intensityTone = (intensity: string): "success" | "warning" | "danger" | "neutral" => {
    switch (intensity) {
        case "hard":
            return "danger";
        case "moderate":
            return "warning";
        case "easy":
            return "success";
        default:
            return "neutral";
    }
};

const renderMarkdown = (text: string): string => {
    try {
        const html = marked.parse(text, { async: false });
        return typeof html === "string" ? html : text;
    } catch {
        return text;
    }
};

export const ReportDetailPage = (): ReactElement => {
    const { id = "" } = useParams();
    const navigate = useNavigate();
    const [report, setReport] = useState<Report | null>(null);
    const [sessions, setSessions] = useState<PlannedSession[]>([]);
    const [isLoading, setIsLoading] = useState(true);
    const [error, setError] = useState<string | null>(null);
    const [isBusy, setIsBusy] = useState(false);

    useEffect(() => {
        let mounted = true;
        setIsLoading(true);
        setError(null);
        fetchReport(id)
            .then((res) => {
                if (!mounted) return;
                setReport(res.report);
                setSessions(res.sessions);
            })
            .catch((err) => mounted && setError(err instanceof Error ? err.message : "Could not load the report."))
            .finally(() => mounted && setIsLoading(false));
        return () => {
            mounted = false;
        };
    }, [id]);

    const bodyHtml = useMemo(() => (report === null ? "" : renderMarkdown(report.body)), [report]);

    const remove = async () => {
        if (report === null) return;
        const note = changedSchedule(report) ? " The sessions it scheduled stay on your calendar." : "";
        if (!window.confirm(`Delete "${report.title}"?${note}`)) return;
        setIsBusy(true);
        try {
            await deleteReport(report.id);
            navigate("/reports");
        } catch (err) {
            setError(err instanceof Error ? err.message : "Could not delete the report.");
            setIsBusy(false);
        }
    };

    if (isLoading) {
        return (
            <Card>
                <LoadingState label="Loading report…" />
            </Card>
        );
    }

    if (report === null) {
        return (
            <Card>
                {error !== null ? (
                    <ErrorState message={error} />
                ) : (
                    <EmptyState title="Report not found" message="It may have been deleted." action={<Link to="/reports" className="btn btn-ghost">Back to reports</Link>} />
                )}
            </Card>
        );
    }

    const today = new Date().toISOString().slice(0, 10);
    const weeks = groupSessionsByWeek(sessions);
    const scheduled = changedSchedule(report);

    return (
        <section aria-live="polite">
            <PageHeader
                eyebrow={`Report · ${formatDateTime(report.createdAt)}${report.author ? ` · ${report.author}` : ""}`}
                title={report.title}
                subtitle={report.summary !== "" ? report.summary : undefined}
                actions={
                    <div className="page-header__actions-inline">
                        <Link className="btn btn-ghost btn-sm" to="/reports">
                            ← All reports
                        </Link>
                        <button type="button" className="btn btn-danger btn-sm" disabled={isBusy} onClick={remove}>
                            Delete
                        </button>
                    </div>
                }
            />

            {error !== null && <ErrorState message={error} />}

            <Card title="Analysis">
                <div className="report-body" dangerouslySetInnerHTML={{ __html: bodyHtml }} />
            </Card>

            {scheduled && (
                <Card
                    title="Schedule changes"
                    eyebrow={describeScheduleWindow(report)}
                    actions={
                        <Link className="btn btn-ghost btn-sm" to="/calendar">
                            Open calendar
                        </Link>
                    }
                >
                    <p className="report-schedule__summary">
                        This report replaced the schedule for {describeScheduleWindow(report)}: it removed{" "}
                        <strong>{report.sessionsRemoved}</strong> planned session{report.sessionsRemoved === 1 ? "" : "s"} and added{" "}
                        <strong>{report.sessionsAdded}</strong>.
                        {sessions.length < report.sessionsAdded &&
                            ` ${report.sessionsAdded - sessions.length} of them have since been removed or replaced by a later report.`}
                    </p>
                    {sessions.length === 0 ? (
                        <EmptyState
                            title="No sessions on the calendar"
                            message={report.sessionsAdded === 0 ? "The report cleared this part of the schedule." : "Its sessions have been removed or replaced since."}
                        />
                    ) : (
                        <table className="record-table report-sessions">
                            <thead>
                                <tr>
                                    <th>Date</th>
                                    <th>Session</th>
                                    <th>Intensity</th>
                                    <th>Distance</th>
                                    <th>Duration</th>
                                    <th>Pace</th>
                                    <th>HR</th>
                                    <th>Notes</th>
                                </tr>
                            </thead>
                            <tbody>
                                {weeks.map((week) => {
                                    const weekEnd = addDays(week.weekStart, 6);
                                    const isCurrentWeek = week.weekStart <= today && today <= weekEnd;
                                    return (
                                        <Fragment key={week.weekStart}>
                                            <tr className="report-sessions__week">
                                                <td colSpan={8}>
                                                    {formatShortDate(week.weekStart)} – {formatShortDate(weekEnd)}
                                                    {isCurrentWeek && " · this week"}
                                                </td>
                                            </tr>
                                            {week.sessions.map((s) => (
                                                <tr
                                                    key={s.id}
                                                    className={s.date === today ? "report-sessions__row--today" : s.date < today ? "report-sessions__row--past" : undefined}
                                                >
                                                    <td className="report-sessions__date">{formatSessionDay(s.date)}</td>
                                                    <td>
                                                        <strong>{s.title || s.trainingType || "Planned session"}</strong>
                                                        {s.title && s.trainingType ? <span className="report-sessions__desc"> · {s.trainingType}</span> : null}
                                                        {s.description ? <span className="report-sessions__desc"> · {s.description}</span> : null}
                                                    </td>
                                                    <td>
                                                        {s.intensity ? <Badge tone={intensityTone(s.intensity)}>{INTENSITY_LABELS[s.intensity] ?? s.intensity}</Badge> : "—"}
                                                    </td>
                                                    <td>{formatDistance(s.targetDistanceMeters)}</td>
                                                    <td>{formatDuration(s.targetDurationSeconds)}</td>
                                                    <td>{formatPace(s.targetPaceSecondsPerKm)}</td>
                                                    <td>
                                                        {s.targetHeartRateMin !== undefined && s.targetHeartRateMin > 0
                                                            ? `${s.targetHeartRateMin}–${s.targetHeartRateMax ?? "?"} bpm`
                                                            : "—"}
                                                    </td>
                                                    <td className="report-sessions__notes">{s.notes ?? ""}</td>
                                                </tr>
                                            ))}
                                        </Fragment>
                                    );
                                })}
                            </tbody>
                        </table>
                    )}
                </Card>
            )}
        </section>
    );
};
