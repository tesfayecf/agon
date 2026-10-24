import type { ReactElement } from "react";
import { Link } from "react-router-dom";
import type { ActivityFile } from "../activity/activity.service";
import type { CalendarPlannedEntry } from "../schedule/schedule.service";
import { getMonthMatrix, getWeekdayLabels } from "./calendar.utils";
import { formatDistance } from "../../shared/utils/format";

const MAX_VISIBLE_ENTRIES = 3;

interface CalendarMonthGridProps {
    year: number;
    month: number;
    activitiesByDate: Map<string, ActivityFile[]>;
    plannedByDate: Map<string, CalendarPlannedEntry[]>;
    onSelectTraining: (id: string) => void;
}

export const CalendarMonthGrid = ({ year, month, activitiesByDate, plannedByDate, onSelectTraining }: CalendarMonthGridProps): ReactElement => {
    const days = getMonthMatrix(year, month);
    const weekdays = getWeekdayLabels();

    return (
        <>
            <div className="calendar__weekdays">
                {weekdays.map((label) => (
                    <div key={label} className="calendar__weekday">
                        {label}
                    </div>
                ))}
            </div>
            <div className="calendar__grid">
                {days.map((day) => {
                    const entries = activitiesByDate.get(day.key) ?? [];
                    const planned = plannedByDate.get(day.key) ?? [];
                    const visiblePlanned = planned.slice(0, MAX_VISIBLE_ENTRIES);
                    const visible = entries.slice(0, MAX_VISIBLE_ENTRIES - visiblePlanned.length);
                    const overflow = entries.length + planned.length - visible.length - visiblePlanned.length;
                    const isDone = entries.length > 0;
                    const classes = [
                        "calendar__day",
                        day.isCurrentMonth ? "" : "calendar__day--outside",
                        day.isToday ? "calendar__day--today" : "",
                        planned.length > 0 ? "calendar__day--planned" : "",
                    ]
                        .filter(Boolean)
                        .join(" ");

                    return (
                        <div key={day.key} className={classes}>
                            <span className="calendar__day-number">
                                {day.date.getDate()}
                                {planned.length > 0 && <span className="calendar__planned-dot" aria-label="Training planned" />}
                            </span>
                            {(entries.length > 0 || planned.length > 0) && (
                                <div className="calendar__entries">
                                    {visiblePlanned.map((p, idx) => {
                                        const label = `${isDone ? "✓" : "○"} ${p.title || p.trainingType || "Planned session"}`;
                                        const target = p.targetDistanceMeters !== undefined && p.targetDistanceMeters > 0 ? ` · ${formatDistance(p.targetDistanceMeters)}` : "";
                                        const className = `calendar__chip calendar__chip--planned${p.intensity ? ` calendar__chip--${p.intensity}` : ""}`;
                                        const title = `Planned: ${p.title || p.trainingType || "session"}${target}`;
                                        return p.source === "report" && p.reportId !== undefined ? (
                                            <Link key={p.id ?? idx} className={className} title={title} to={`/reports/${encodeURIComponent(p.reportId)}`}>
                                                {label}
                                                {target}
                                            </Link>
                                        ) : (
                                            <span key={p.id ?? idx} className={className} title={title}>
                                                {label}
                                                {target}
                                            </span>
                                        );
                                    })}
                                    {visible.map((file) => (
                                        <button
                                            key={file.id}
                                            type="button"
                                            className="calendar__chip"
                                            title={`${file.name ?? file.filename} · ${formatDistance(file.distanceMeters)}`}
                                            onClick={() => onSelectTraining(file.id)}
                                        >
                                            {file.name ?? file.filename}
                                            {file.distanceMeters !== undefined && file.distanceMeters > 0
                                                ? ` · ${formatDistance(file.distanceMeters)}`
                                                : ""}
                                        </button>
                                    ))}
                                    {overflow > 0 && <span className="calendar__chip-more">+{overflow} more</span>}
                                </div>
                            )}
                        </div>
                    );
                })}
            </div>
        </>
    );
};
