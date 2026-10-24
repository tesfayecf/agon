import { apiRequest } from "../../shared/api/client";
import type { ActivityFile } from "../activity/activity.service";

export interface PlannedSession {
    id: string;
    date: string; // YYYY-MM-DD
    trainingType?: string;
    title?: string;
    description?: string;
    targetDistanceMeters?: number;
    targetDurationSeconds?: number;
    targetPaceSecondsPerKm?: number;
    targetHeartRateMin?: number;
    targetHeartRateMax?: number;
    intensity?: string; // easy | moderate | hard | recovery
    notes?: string;
    /** Set when an AI report scheduled the session. */
    reportId?: string;
    createdAt?: string;
}

export interface CalendarPlannedEntry {
    id?: string;
    trainingType?: string;
    title?: string;
    targetDistanceMeters?: number;
    targetDurationSeconds?: number;
    targetPaceSecondsPerKm?: number;
    targetHeartRateMin?: number;
    targetHeartRateMax?: number;
    intensity?: string;
    description?: string;
    notes?: string;
    /** "manual": added by hand; "report": scheduled by an AI report. */
    source: "manual" | "report";
    reportId?: string;
    isCompleted: boolean;
}

export interface CalendarDayView {
    date: string;
    isToday: boolean;
    completed: ActivityFile[];
    planned: CalendarPlannedEntry[];
}

export interface CalendarWeekPayload {
    weekStart: string;
    weekEnd: string;
    days: CalendarDayView[];
}

export const fetchCalendarWeek = async (date: string): Promise<CalendarWeekPayload> => {
    return apiRequest({ method: "GET", path: `/api/calendar/week?date=${encodeURIComponent(date)}` });
};

/** Days within start..end (YYYY-MM-DD) that have planned sessions; other days are omitted. */
export const fetchCalendarPlanned = async (start: string, end: string): Promise<{ days: CalendarDayView[] }> => {
    return apiRequest({
        method: "GET",
        path: `/api/calendar/planned?start=${encodeURIComponent(start)}&end=${encodeURIComponent(end)}`,
    });
};

export const createPlannedSession = async (
    input: Omit<PlannedSession, "id" | "createdAt" | "reportId">,
): Promise<PlannedSession> => {
    return apiRequest({
        method: "POST",
        path: "/api/schedule/planned",
        body: input,
    });
};

export const deletePlannedSession = async (id: string): Promise<{ status: string }> => {
    return apiRequest({ method: "DELETE", path: `/api/schedule/planned/${encodeURIComponent(id)}` });
};
