import { apiRequest } from "../../shared/api/client";
import type { PlannedSession } from "../schedule/schedule.service";

/** An AI agent's analysis of the athlete's progress and current state. */
export interface Report {
    id: string;
    title: string;
    summary?: string;
    body: string; // Markdown
    author?: string;
    /** First day of the schedule window the report rewrote; absent when it left the schedule alone. */
    scheduleFrom?: string;
    /** Last day of that window; absent with a scheduleFrom means "from then on". */
    scheduleTo?: string;
    sessionsAdded: number;
    sessionsRemoved: number;
    createdAt: string;
}

export interface ReportDetailPayload {
    report: Report;
    /** Sessions the report scheduled that are still on the calendar. */
    sessions: PlannedSession[];
}

export const fetchReports = async (): Promise<{ reports: Report[] }> => {
    return apiRequest({ method: "GET", path: "/api/reports" });
};

export const fetchReport = async (id: string): Promise<ReportDetailPayload> => {
    return apiRequest({ method: "GET", path: `/api/reports/${encodeURIComponent(id)}` });
};

export const deleteReport = async (id: string): Promise<{ deleted: boolean; id: string }> => {
    return apiRequest({ method: "DELETE", path: `/api/reports/${encodeURIComponent(id)}` });
};

export const changedSchedule = (report: Report): boolean => report.scheduleFrom !== undefined && report.scheduleFrom !== "";

const formatDay = (date: string): string =>
    new Date(`${date}T00:00:00Z`).toLocaleDateString(undefined, { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" });

/** "12 Oct 2026 – 3 Jan 2027", or "12 Oct 2026 onwards" for an open-ended window. */
export const describeScheduleWindow = (report: Report, format: (date: string) => string = formatDay): string => {
    if (!changedSchedule(report)) return "";
    const from = format(report.scheduleFrom as string);
    return report.scheduleTo ? `${from} – ${format(report.scheduleTo)}` : `${from} onwards`;
};

/** Plain-text excerpt of a Markdown body, cut at a word boundary. */
export const excerpt = (markdown: string, maxLength = 180): string => {
    const plain = markdown
        .replace(/```[\s\S]*?```/g, " ")
        .replace(/!?\[([^\]]*)\]\([^)]*\)/g, "$1")
        .replace(/^#{1,6}\s+/gm, "")
        .replace(/^\s*(?:[-*+]|\d+\.|>)\s+/gm, "")
        .replace(/[*_~`|]/g, "")
        .replace(/\s+/g, " ")
        .trim();
    return plain.length > maxLength ? `${plain.slice(0, maxLength).replace(/\s+\S*$/, "")}…` : plain;
};

export interface ScheduleWeek {
    /** Monday of the week (YYYY-MM-DD). */
    weekStart: string;
    sessions: PlannedSession[];
}

const toUtcDate = (date: string): Date => new Date(`${date}T00:00:00Z`);

export const mondayOf = (date: string): string => {
    const d = toUtcDate(date);
    d.setUTCDate(d.getUTCDate() - ((d.getUTCDay() + 6) % 7));
    return d.toISOString().slice(0, 10);
};

export const addDays = (date: string, days: number): string => {
    const d = toUtcDate(date);
    d.setUTCDate(d.getUTCDate() + days);
    return d.toISOString().slice(0, 10);
};

/** Groups dated sessions into Monday-first calendar weeks, in date order. */
export const groupSessionsByWeek = (sessions: PlannedSession[]): ScheduleWeek[] => {
    const weeks = new Map<string, PlannedSession[]>();
    const sorted = [...sessions].sort((a, b) => a.date.localeCompare(b.date));
    for (const s of sorted) {
        const key = mondayOf(s.date);
        weeks.set(key, [...(weeks.get(key) ?? []), s]);
    }
    return [...weeks.entries()].map(([weekStart, list]) => ({ weekStart, sessions: list }));
};
