import { useEffect, useState, type ReactElement } from "react";
import { Link } from "react-router-dom";

import { changedSchedule, deleteReport, describeScheduleWindow, excerpt, fetchReports, type Report } from "./reports.service";
import { PageHeader } from "../../shared/components/PageHeader";
import { Card } from "../../shared/components/Card";
import { Badge } from "../../shared/components/Badge";
import { LoadingState, EmptyState, ErrorState } from "../../shared/components/StateViews";
import { formatDateTime } from "../../shared/utils/format";

const EXAMPLE_PROMPT =
    "Read my training in Agon, write a report on my current form and adjust my schedule up to the half marathon on 12 April.";

export const ReportsPage = (): ReactElement => {
    const [reports, setReports] = useState<Report[]>([]);
    const [isLoading, setIsLoading] = useState(true);
    const [error, setError] = useState<string | null>(null);
    const [busyIds, setBusyIds] = useState<string[]>([]);

    useEffect(() => {
        let mounted = true;
        fetchReports()
            .then((res) => mounted && setReports(res.reports))
            .catch((err) => mounted && setError(err instanceof Error ? err.message : "Could not load reports."))
            .finally(() => mounted && setIsLoading(false));
        return () => {
            mounted = false;
        };
    }, []);

    const remove = async (report: Report) => {
        const note = changedSchedule(report) ? " The sessions it scheduled stay on your calendar." : "";
        if (!window.confirm(`Delete "${report.title}"?${note}`)) return;
        setBusyIds((prev) => [...prev, report.id]);
        setError(null);
        try {
            await deleteReport(report.id);
            setReports((prev) => prev.filter((r) => r.id !== report.id));
        } catch (err) {
            setError(err instanceof Error ? err.message : "Could not delete the report.");
        } finally {
            setBusyIds((prev) => prev.filter((id) => id !== report.id));
        }
    };

    return (
        <section aria-live="polite">
            <PageHeader
                eyebrow="Coaching"
                title="Reports"
                subtitle="Analyses of your progress and current state, written by AI agents over MCP. A report can also update your upcoming schedule."
            />

            {error !== null && <ErrorState message={error} />}
            {isLoading ? (
                <Card>
                    <LoadingState label="Loading reports…" />
                </Card>
            ) : reports.length === 0 ? (
                <Card>
                    <EmptyState
                        title="No reports yet"
                        message="Ask an AI assistant connected to Agon's MCP server to analyse your training. Its report appears here, and it can update your upcoming schedule."
                    />
                </Card>
            ) : (
                <div className="report-list">
                    {reports.map((report) => {
                        const busy = busyIds.includes(report.id);
                        const scheduled = changedSchedule(report);
                        return (
                            <article key={report.id} className={`report-card${scheduled ? " report-card--schedule" : ""}`}>
                                <div className="report-card__body">
                                    <div className="report-card__meta">
                                        <time dateTime={report.createdAt}>{formatDateTime(report.createdAt)}</time>
                                        {report.author !== undefined && report.author !== "" && <span>· {report.author}</span>}
                                    </div>
                                    <Link to={`/reports/${encodeURIComponent(report.id)}`} className="report-card__title">
                                        {report.title}
                                    </Link>
                                    <p className="report-card__summary">
                                        {report.summary !== undefined && report.summary !== "" ? report.summary : excerpt(report.body)}
                                    </p>
                                    {scheduled && (
                                        <div className="report-card__schedule">
                                            <Badge tone="warning">Schedule updated</Badge>
                                            <span>{describeScheduleWindow(report)}</span>
                                            <span className="report-card__counts">
                                                +{report.sessionsAdded} / −{report.sessionsRemoved} sessions
                                            </span>
                                        </div>
                                    )}
                                </div>
                                <div className="report-card__actions">
                                    <Link className="btn btn-ghost btn-sm" to={`/reports/${encodeURIComponent(report.id)}`}>
                                        Read
                                    </Link>
                                    <button type="button" className="btn btn-sm btn-danger" disabled={busy} onClick={() => remove(report)}>
                                        Delete
                                    </button>
                                </div>
                            </article>
                        );
                    })}
                </div>
            )}

            <Card className="report-note-card">
                <p className="card__note">
                    <strong>Try asking your assistant:</strong> “{EXAMPLE_PROMPT}” Reports can change the schedule from today onwards, as
                    far ahead as needed. Past sessions are never touched.
                </p>
            </Card>
        </section>
    );
};
