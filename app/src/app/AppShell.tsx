import { useState, type ReactElement, type ReactNode } from "react";
import { NavLink, Outlet, useNavigate } from "react-router-dom";
import { uploadActivityFiles } from "../features/activity/activity.service";

const SIDEBAR_KEY = "agon.sidebar.collapsed";

const readCollapsed = (): boolean => {
    try {
        return window.localStorage.getItem(SIDEBAR_KEY) === "1";
    } catch {
        return false;
    }
};

/* Icons are inline SVGs (stroke = currentColor) so they inherit the link's
   colour in every theme instead of depending on a glyph font. */
const Icon = ({ children, strokeWidth = 1.8 }: { children: ReactNode; strokeWidth?: number }): ReactElement => (
    <svg
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth={strokeWidth}
        strokeLinecap="round"
        strokeLinejoin="round"
        aria-hidden="true"
        focusable="false"
    >
        {children}
    </svg>
);

const DashboardIcon = (): ReactElement => (
    <Icon>
        <rect x="3" y="3" width="7.5" height="7.5" rx="2" />
        <rect x="13.5" y="3" width="7.5" height="7.5" rx="2" />
        <rect x="3" y="13.5" width="7.5" height="7.5" rx="2" />
        <rect x="13.5" y="13.5" width="7.5" height="7.5" rx="2" />
    </Icon>
);

const CalendarIcon = (): ReactElement => (
    <Icon>
        <rect x="3" y="4.5" width="18" height="16.5" rx="3" />
        <path d="M3 9.8h18" />
        <path d="M8 2.6v3.8M16 2.6v3.8" />
    </Icon>
);

const TrainingsIcon = (): ReactElement => (
    <Icon>
        <path d="M3 12h3.6l2.4-6.2 4.1 12.4L15 12h6" />
    </Icon>
);

const ReportsIcon = (): ReactElement => (
    <Icon>
        <path d="M9 3.5h6a1.5 1.5 0 0 1 0 3H9a1.5 1.5 0 0 1 0-3Z" />
        <path d="M15 5h2a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2h2" />
        <path d="M9 12h6M9 16h4" />
    </Icon>
);

const SettingsIcon = (): ReactElement => (
    <Icon>
        <path d="M4 6h9M17.5 6H20M4 12h3.5M12 12h8M4 18h9M17.5 18H20" />
        <circle cx="15" cy="6" r="2.2" />
        <circle cx="9.5" cy="12" r="2.2" />
        <circle cx="15" cy="18" r="2.2" />
    </Icon>
);

const UploadIcon = (): ReactElement => (
    <Icon strokeWidth={2}>
        <path d="M12 15.5V4" />
        <path d="m7.5 8.5 4.5-4.5 4.5 4.5" />
        <path d="M4.5 14.5v4a2 2 0 0 0 2 2h11a2 2 0 0 0 2-2v-4" />
    </Icon>
);

const ChevronIcon = ({ direction }: { direction: "left" | "right" }): ReactElement => (
    <Icon strokeWidth={2}>
        <path d={direction === "left" ? "m14 6-6 6 6 6" : "m10 6 6 6-6 6"} />
    </Icon>
);

const NAV_ITEMS: ReadonlyArray<{ to: string; label: string; end: boolean; Icon: () => ReactElement }> = [
    { to: "/", label: "Dashboard", end: true, Icon: DashboardIcon },
    { to: "/calendar", label: "Calendar", end: false, Icon: CalendarIcon },
    { to: "/tracks", label: "Trainings", end: false, Icon: TrainingsIcon },
    { to: "/reports", label: "Reports", end: false, Icon: ReportsIcon },
    { to: "/settings", label: "Settings", end: false, Icon: SettingsIcon },
];

export const AppShell = (): ReactElement => {
    const navigate = useNavigate();
    const [isUploading, setIsUploading] = useState(false);
    const [isCollapsed, setIsCollapsed] = useState(readCollapsed);

    const toggleSidebar = (): void => {
        setIsCollapsed((prev) => {
            const next = !prev;
            try {
                window.localStorage.setItem(SIDEBAR_KEY, next ? "1" : "0");
            } catch {
                // Storage can be unavailable (private mode); the toggle still works for this visit.
            }
            return next;
        });
    };

    const handleSidebarUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
        const nextFiles = e.target.files;
        if (!nextFiles || nextFiles.length === 0) return;
        setIsUploading(true);
        try {
            await uploadActivityFiles(nextFiles);
            navigate("/tracks");
        } catch (err) {
            alert("Upload failed");
        } finally {
            setIsUploading(false);
            e.target.value = "";
        }
    };

    return (
        <div className={`app-layout${isCollapsed ? " is-collapsed" : ""}`}>
            <a href="#main-content" className="skip-link">
                Skip to content
            </a>

            <aside className="sidebar">
                <div className="sidebar__top">
                    <div className="sidebar__brand">
                        <span className="sidebar__brand-mark" aria-hidden="true">A</span>
                        <div className="sidebar__brand-text">
                            <p className="sidebar__brand-name">Agon</p>
                            <p className="sidebar__brand-sub">Training Log</p>
                        </div>
                    </div>
                    <button
                        type="button"
                        className="sidebar__toggle"
                        onClick={toggleSidebar}
                        aria-expanded={!isCollapsed}
                        aria-controls="sidebar-nav"
                        aria-label={isCollapsed ? "Expand sidebar" : "Collapse sidebar"}
                        title={isCollapsed ? "Expand sidebar" : "Collapse sidebar"}
                    >
                        <ChevronIcon direction={isCollapsed ? "right" : "left"} />
                    </button>
                </div>

                <label className={`sidebar__upload file-input-btn${isUploading ? " is-busy" : ""}`}>
                    <span className="sidebar__upload-icon">
                        <UploadIcon />
                    </span>
                    <span className="sidebar__upload-label">{isUploading ? "Uploading…" : "Upload Training"}</span>
                    <input
                        type="file"
                        multiple
                        accept=".fit,.tcx"
                        onChange={handleSidebarUpload}
                        disabled={isUploading}
                        aria-label="Upload FIT or TCX training file"
                    />
                </label>

                <nav className="sidebar__nav" id="sidebar-nav" aria-label="Main navigation">
                    <p className="sidebar__nav-heading" aria-hidden="true">
                        Menu
                    </p>
                    {NAV_ITEMS.map((item) => (
                        <NavLink
                            key={item.to}
                            to={item.to}
                            end={item.end}
                            title={item.label}
                            className={({ isActive }) => `nav-link${isActive ? " is-active" : ""}`}
                        >
                            <span className="nav-link__icon" aria-hidden="true">
                                <item.Icon />
                            </span>
                            {/* Wrapped so the mobile bottom bar can hide the text
                                visually while keeping it for screen readers. */}
                            <span className="nav-link__label">{item.label}</span>
                        </NavLink>
                    ))}
                </nav>

                <footer className="sidebar__footer">
                    <p>© {new Date().getFullYear()} Agon</p>
                    <span className="sidebar__footer-version">v1.4.0</span>
                </footer>
            </aside>

            <main className="app-content" id="main-content" tabIndex={-1}>
                <Outlet />
            </main>
        </div>
    );
};
