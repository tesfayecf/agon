import { describe, expect, it } from "vitest";
import { addDays, changedSchedule, describeScheduleWindow, excerpt, groupSessionsByWeek, mondayOf, type Report } from "./reports.service";

const report = (overrides: Partial<Report> = {}): Report => ({
    id: "report-1",
    title: "Review",
    body: "Body",
    sessionsAdded: 0,
    sessionsRemoved: 0,
    createdAt: "2026-10-17T08:00:00Z",
    ...overrides,
});

describe("schedule window", () => {
    it("is empty when the report left the schedule alone", () => {
        expect(changedSchedule(report())).toBe(false);
        expect(describeScheduleWindow(report())).toBe("");
    });

    it("describes closed and open-ended windows", () => {
        const id = (d: string) => d;
        expect(describeScheduleWindow(report({ scheduleFrom: "2026-10-20", scheduleTo: "2026-12-31" }), id)).toBe("2026-10-20 – 2026-12-31");
        expect(describeScheduleWindow(report({ scheduleFrom: "2026-10-20" }), id)).toBe("2026-10-20 onwards");
    });
});

describe("excerpt", () => {
    it("strips Markdown and cuts at a word boundary", () => {
        expect(excerpt("## Load\n\n- **Acute** load is [up](http://x) 12%")).toBe("Load Acute load is up 12%");
        expect(excerpt("one two three four", 9)).toBe("one two…");
    });
});

describe("schedule week helpers", () => {
    it("finds the Monday of a week", () => {
        expect(mondayOf("2026-10-18")).toBe("2026-10-12"); // Sunday
        expect(mondayOf("2026-10-12")).toBe("2026-10-12"); // Monday
        expect(addDays("2026-12-29", 7)).toBe("2027-01-05");
    });

    it("groups dated sessions into calendar weeks in date order", () => {
        const weeks = groupSessionsByWeek([
            { id: "a", date: "2026-10-18", title: "Race" },
            { id: "b", date: "2026-10-11", title: "Easy" },
            { id: "c", date: "2026-10-13", title: "Sharpener" },
        ]);
        expect(weeks.map((w) => w.weekStart)).toEqual(["2026-10-05", "2026-10-12"]);
        expect(weeks[1]?.sessions.map((s) => s.title)).toEqual(["Sharpener", "Race"]);
    });
});
