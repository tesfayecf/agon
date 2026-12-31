import { useEffect, useMemo, useState, type ReactElement } from "react";
import { Link } from "react-router-dom";
import { deleteActivityFile, fetchActivityFiles, uploadActivityFiles, type ActivityFile, type ActivityFilterParams } from "./activity.service";
import { PageHeader } from "../../shared/components/PageHeader";
import { Card } from "../../shared/components/Card";
import { LoadingState, EmptyState, ErrorState } from "../../shared/components/StateViews";
import { formatDayMonth, formatDistance, formatDuration, formatElevation, formatHeartRate, formatPace } from "../../shared/utils/format";
import { WORKOUT_TYPE_LABELS } from "./intervals";

interface FilterState {
    q: string;
    tag: string;
    dateFrom: string;
    dateTo: string;
    minDistanceKm: string;
    maxDistanceKm: string;
}

const EMPTY_FILTERS: FilterState = { q: "", tag: "", dateFrom: "", dateTo: "", minDistanceKm: "", maxDistanceKm: "" };

/** Most recent activity first; a training without an activity date falls back to its upload time. */
const newestFirst = (a: ActivityFile, b: ActivityFile): number =>
    (b.activityDate || b.createdAt || "").localeCompare(a.activityDate || a.createdAt || "");

const toParams = (filters: FilterState): ActivityFilterParams => {
    const params: ActivityFilterParams = {};
    if (filters.q.trim() !== "") params.q = filters.q.trim();
    if (filters.tag.trim() !== "") params.tag = filters.tag.trim();
    if (filters.dateFrom !== "") params.dateFrom = filters.dateFrom;
    if (filters.dateTo !== "") params.dateTo = filters.dateTo;
    if (filters.minDistanceKm.trim() !== "") params.minDistance = Number(filters.minDistanceKm) * 1000;
    if (filters.maxDistanceKm.trim() !== "") params.maxDistance = Number(filters.maxDistanceKm) * 1000;
    return params;
};

interface ActiveChip {
    key: keyof FilterState;
    label: string;
}

export const TracksPage = (): ReactElement => {
    const [files, setFiles] = useState<ActivityFile[]>([]);
    const [isLoading, setIsLoading] = useState(true);
    const [isUploading, setIsUploading] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [filters, setFilters] = useState<FilterState>(EMPTY_FILTERS);
    const [deletingId, setDeletingId] = useState<string | null>(null);

    const loadFiles = (activeFilters: FilterState) => {
        setIsLoading(true);
        fetchActivityFiles(toParams(activeFilters))
            .then((res) => setFiles([...(res.files || [])].sort(newestFirst)))
            .catch((err) => setError(err instanceof Error ? err.message : "Could not load trainings."))
            .finally(() => setIsLoading(false));
    };

    // Debounce so search/filter changes update results without extra navigation.
    useEffect(() => {
        const handle = setTimeout(() => loadFiles(filters), 250);
        return () => clearTimeout(handle);
    }, [filters]);

    const handleUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
        const nextFiles = e.target.files;
        if (!nextFiles || nextFiles.length === 0) return;
        setIsUploading(true);
        setError(null);
        try {
            await uploadActivityFiles(nextFiles);
            loadFiles(filters);
        } catch (err) {
            setError(err instanceof Error ? err.message : "Upload failed");
        } finally {
            setIsUploading(false);
            e.target.value = "";
        }
    };

    const handleDelete = async (file: ActivityFile) => {
        const label = file.name || file.filename;
        if (!window.confirm(`Delete "${label}"? This cannot be undone.`)) return;
        setDeletingId(file.id);
        setError(null);
        try {
            await deleteActivityFile(file.id);
            setFiles((prev) => prev.filter((item) => item.id !== file.id));
        } catch (err) {
            setError(err instanceof Error ? err.message : "Could not delete training.");
        } finally {
            setDeletingId(null);
        }
    };

    const setFilter = (key: keyof FilterState, value: string) => setFilters((prev) => ({ ...prev, [key]: value }));
    const clearFilter = (key: keyof FilterState) => setFilters((prev) => ({ ...prev, [key]: "" }));
    const clearAll = () => setFilters(EMPTY_FILTERS);

    const activeChips = useMemo<ActiveChip[]>(() => {
        const chips: ActiveChip[] = [];
        if (filters.q.trim() !== "") chips.push({ key: "q", label: `Search: "${filters.q.trim()}"` });
        if (filters.tag.trim() !== "") chips.push({ key: "tag", label: `Tag: ${filters.tag.trim()}` });
        if (filters.dateFrom !== "") chips.push({ key: "dateFrom", label: `From: ${filters.dateFrom}` });
        if (filters.dateTo !== "") chips.push({ key: "dateTo", label: `To: ${filters.dateTo}` });
        if (filters.minDistanceKm.trim() !== "") chips.push({ key: "minDistanceKm", label: `Min: ${filters.minDistanceKm} km` });
        if (filters.maxDistanceKm.trim() !== "") chips.push({ key: "maxDistanceKm", label: `Max: ${filters.maxDistanceKm} km` });
        return chips;
    }, [filters]);

    const hasActiveFilters = activeChips.length > 0;

    return (
        <section aria-live="polite">
            <PageHeader
                eyebrow="Library"
                title="Trainings"
                subtitle="All uploaded training sessions, most recent first."
                actions={
                    <label className="btn btn-primary file-input-btn">
                        <svg
                            className="btn__icon"
                            viewBox="0 0 24 24"
                            fill="none"
                            stroke="currentColor"
                            strokeWidth={2}
                            strokeLinecap="round"
                            strokeLinejoin="round"
                            aria-hidden="true"
                            focusable="false"
                        >
                            <path d="M12 15.5V4" />
                            <path d="m7.5 8.5 4.5-4.5 4.5 4.5" />
                            <path d="M4.5 14.5v4a2 2 0 0 0 2 2h11a2 2 0 0 0 2-2v-4" />
                        </svg>
                        <span>{isUploading ? "Uploading…" : "Upload training"}</span>
                        <input
                            type="file"
                            multiple
                            accept=".fit,.tcx"
                            onChange={handleUpload}
                            disabled={isUploading}
                            aria-label="Upload training files, FIT or TCX"
                        />
                    </label>
                }
            />

            {error !== null && <ErrorState message={error} />}

            <Card>
                <div className="filter-bar">
                    <input
                        type="search"
                        className="filter-bar__search"
                        placeholder="Search by name or tag…"
                        value={filters.q}
                        onChange={(e) => setFilter("q", e.target.value)}
                        aria-label="Search trainings"
                    />
                    <div className="filter-bar__field">
                        <label htmlFor="filter-tag">Tag</label>
                        <input id="filter-tag" type="text" value={filters.tag} onChange={(e) => setFilter("tag", e.target.value)} placeholder="e.g. intervals" />
                    </div>
                    <div className="filter-bar__field">
                        <label htmlFor="filter-date-from">From</label>
                        <input id="filter-date-from" type="date" value={filters.dateFrom} onChange={(e) => setFilter("dateFrom", e.target.value)} />
                    </div>
                    <div className="filter-bar__field">
                        <label htmlFor="filter-date-to">To</label>
                        <input id="filter-date-to" type="date" value={filters.dateTo} onChange={(e) => setFilter("dateTo", e.target.value)} />
                    </div>
                    <div className="filter-bar__field">
                        <label htmlFor="filter-min-distance">Min km</label>
                        <input id="filter-min-distance" type="number" min="0" step="0.1" value={filters.minDistanceKm} onChange={(e) => setFilter("minDistanceKm", e.target.value)} />
                    </div>
                    <div className="filter-bar__field">
                        <label htmlFor="filter-max-distance">Max km</label>
                        <input id="filter-max-distance" type="number" min="0" step="0.1" value={filters.maxDistanceKm} onChange={(e) => setFilter("maxDistanceKm", e.target.value)} />
                    </div>
                </div>

                {hasActiveFilters && (
                    <div className="filter-chips">
                        {activeChips.map((chip) => (
                            <button type="button" key={chip.key} className="filter-chip" onClick={() => clearFilter(chip.key)}>
                                {chip.label} <span aria-hidden="true">×</span>
                            </button>
                        ))}
                        <button type="button" className="btn btn-ghost btn-sm" onClick={clearAll}>
                            Clear all
                        </button>
                    </div>
                )}

                <p className="filter-result-count">
                    {isLoading ? "Searching…" : `${files.length} training${files.length === 1 ? "" : "s"} found`}
                </p>

                {isLoading && <LoadingState label="Loading trainings…" />}
                {!isLoading && files.length === 0 && hasActiveFilters && (
                    <EmptyState
                        title="No trainings match these filters"
                        message="Try widening the date range, distance range, or clearing a filter."
                        action={
                            <button type="button" className="btn btn-sm" onClick={clearAll}>
                                Clear all filters
                            </button>
                        }
                    />
                )}
                {!isLoading && files.length === 0 && !hasActiveFilters && (
                    <EmptyState
                        title="No trainings uploaded yet"
                        message="Use “Upload training” above to add your first FIT or TCX file."
                    />
                )}
                {!isLoading && files.length > 0 && (
                    <div className="tracks-table">
                        <div className="tracks-table__head" aria-hidden="true">
                            <span>Date</span>
                            <span>Type</span>
                            <span>Name</span>
                            <span className="is-num">Distance</span>
                            <span className="is-num">Time</span>
                            <span className="is-num">Pace</span>
                            <span className="is-num">Elev.</span>
                            <span className="is-num">HR</span>
                            <span>Tags</span>
                            <span />
                        </div>
                        {files.map((file) => {
                            const wt = file.workoutType ?? "";
                            const isWT = wt !== "";
                            const reps = (file.intervals ?? []).filter((iv) => iv.kind === "work").length;
                            const typeLabel = !isWT ? file.fileType?.toUpperCase() || "Training"
                                : wt === "intervals" && reps > 0 ? `${WORKOUT_TYPE_LABELS.intervals} ${reps}×`
                                : WORKOUT_TYPE_LABELS[wt];
                            const rowClass = isWT ? ` tracks-table__row--${wt}` : "";
                            const ds = file.durationSeconds;
                            const dm = file.distanceMeters;
                            const pc = ds !== undefined && ds > 0 && dm !== undefined && dm > 0
                                ? ds / (dm / 1000)
                                : undefined;
                            return (
                            <Link key={file.id} to={`/tracks/${file.id}`} className={`tracks-table__row${rowClass}`}>
                                <span className="tracks-table__date">{file.activityDate ? formatDayMonth(file.activityDate) : "—"}</span>
                                <span className="tracks-table__type">{typeLabel}</span>
                                <span className="tracks-table__name" title={file.name || file.filename}>{file.name || file.filename}</span>
                                <span className="tracks-table__num tracks-table__dist">{formatDistance(file.distanceMeters)}</span>
                                <span className="tracks-table__num">{ds !== undefined && ds > 0 ? formatDuration(ds) : "—"}</span>
                                <span className="tracks-table__num">{formatPace(pc)}</span>
                                <span className="tracks-table__num">{file.elevationGain !== undefined && file.elevationGain > 0 ? `↑ ${formatElevation(file.elevationGain)}` : "—"}</span>
                                <span className="tracks-table__num">{file.avgHeartRate !== undefined && file.avgHeartRate > 0 ? formatHeartRate(file.avgHeartRate) : "—"}</span>
                                <span className="tracks-table__tag">{file.tags ?? ""}</span>
                                <button
                                    type="button"
                                    className="icon-btn icon-btn--danger tracks-table__delete"
                                    title="Delete training"
                                    aria-label={`Delete ${file.name || file.filename}`}
                                    disabled={deletingId === file.id}
                                    onClick={(e) => { e.preventDefault(); e.stopPropagation(); handleDelete(file); }}
                                >
                                    ✕
                                </button>
                            </Link>
                            );
                        })}
                    </div>
                )}
            </Card>
        </section>
    );
};
