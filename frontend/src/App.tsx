import { useEffect, useMemo, useRef, useState, type FormEvent, type ReactNode } from "react";
import { ApiError, apiRequest, apiRequestPage, type ApiPage } from "./api";
import "./App.css";

type Role = "student" | "lecturer" | "admin" | "bursar" | "librarian";
type View =
  | "overview"
  | "profile"
  | "courses"
  | "results"
  | "attendance"
  | "transcript"
  | "fees"
  | "notifications"
  | "support"
  | "reports"
  | "admissions"
  | "catalogue"
  | "messaging"
  | "gateway"
  | "finance"
  | "library";

interface User {
  id: string;
  first_name: string;
  surname: string;
  middle_name?: string;
  email: string;
  phone?: string;
  role: Role;
  department_id?: number;
  level?: number;
}

interface Enrollment {
  id: number;
  course_code: string;
  credit_units: number;
  session: string;
  semester: string;
  status: string;
}

interface Invoice {
  id: number;
  invoice_number: string;
  fee_type: string;
  session: string;
  amount: number;
  status: string;
  due_date: string;
}

interface Result {
  id: number;
  course_code: string;
  session: string;
  semester: string;
  score: number;
  grade: string;
  grade_point: number;
  credit_units: number;
  approved: boolean;
}

interface Attendance {
  id: number;
  student_id: string;
  course_code: string;
  session: string;
  semester: string;
  class_date: string;
  status: string;
}

interface Notification {
  id: number;
  title: string;
  message: string;
  type: string;
  is_read: boolean;
  created_at: string;
}

interface StudentDashboard {
  profile: User;
  registered_courses: Enrollment[];
  outstanding_invoices: Invoice[];
  notifications: Notification[];
  recent_results: Result[];
  unread_notifications: number;
  cgpa: number;
}

interface DashboardSummary {
  total_students: number;
  total_applicants: number;
  total_departments: number;
  total_courses: number;
}

interface Course {
  code: string;
  title: string;
  description?: string;
  credit_units: number;
  department_id: number;
  level: number;
  semester: string;
  max_capacity: number;
  current_enrolled: number;
  is_active: boolean;
}

interface AdmissionApplication {
  id: number;
  application_no: string;
  applicant_name: string;
  email: string;
  programme: string;
  session: string;
  status: string;
  created_at: string;
}

interface ChannelConfig {
  channel: string;
  provider_id: string;
  enabled: boolean;
  updated_at: string;
}

interface PaymentConfig {
  provider: string;
  environment: string;
  enabled: boolean;
  currencies: string[];
  payment_methods: string[];
  secret_stored: boolean;
  updated_at: string;
}

interface NavigationItem {
  id: View;
  label: string;
  icon: string;
}

interface Column<T> {
  label: string;
  render: (row: T) => ReactNode;
}

const appLoadedAt = new Date();
const copyrightYear = appLoadedAt.getFullYear();
const displayedDate = new Intl.DateTimeFormat(undefined, { dateStyle: "full" }).format(appLoadedAt);

const navigation: Record<Role, NavigationItem[]> = {
  student: [
    { id: "overview", label: "Overview", icon: "◫" },
    { id: "profile", label: "My profile", icon: "○" },
    { id: "courses", label: "My courses", icon: "▤" },
    { id: "results", label: "Results", icon: "▧" },
    { id: "transcript", label: "Transcript", icon: "▥" },
    { id: "attendance", label: "Attendance", icon: "◷" },
    { id: "fees", label: "Fees", icon: "◇" },
    { id: "notifications", label: "Notifications", icon: "◉" },
    { id: "support", label: "Support", icon: "?" },
  ],
  lecturer: [
    { id: "overview", label: "Overview", icon: "◫" },
    { id: "attendance", label: "Attendance", icon: "◷" },
    { id: "results", label: "Result workflow", icon: "▧" },
  ],
  admin: [
    { id: "overview", label: "Overview", icon: "◫" },
    { id: "reports", label: "Institution reports", icon: "▥" },
    { id: "admissions", label: "Admissions", icon: "▣" },
    { id: "catalogue", label: "Course catalogue", icon: "▤" },
    { id: "messaging", label: "Notifications", icon: "◉" },
  ],
  bursar: [
    { id: "overview", label: "Overview", icon: "◫" },
    { id: "finance", label: "Finance", icon: "◇" },
    { id: "gateway", label: "Payment gateway", icon: "⇄" },
  ],
  librarian: [
    { id: "overview", label: "Overview", icon: "◫" },
    { id: "library", label: "Library services", icon: "▤" },
  ],
};

const titles: Record<View, { title: string; description: string }> = {
  overview: { title: "Overview", description: "A clear view of your campus work and next steps." },
  profile: { title: "My profile", description: "Your institutional identity and contact information." },
  courses: { title: "My courses", description: "Review your registrations and manage course enrolment." },
  results: { title: "Results", description: "Review academic results and available result workflows." },
  attendance: { title: "Attendance", description: "Review attendance activity recorded for your account." },
  transcript: { title: "Academic transcript", description: "Review your cumulative academic record." },
  fees: { title: "Fees and invoices", description: "Review outstanding student invoices." },
  notifications: { title: "Notifications", description: "Keep up with important updates from your institution." },
  support: { title: "Student support", description: "Send a request to the institutional support team." },
  reports: { title: "Institution reports", description: "Review institution-level operational indicators." },
  admissions: { title: "Admissions", description: "Review the current admissions pipeline." },
  catalogue: { title: "Course catalogue", description: "Browse and maintain the institutional course catalogue." },
  messaging: { title: "Notification channels", description: "Manage the channels enabled for your institution." },
  gateway: { title: "Payment gateway", description: "Check payment integration status without exposing secrets." },
  finance: { title: "Finance", description: "Student finance reporting and reconciliation." },
  library: { title: "Library services", description: "Library tools for your institution." },
};

function isRole(value: string): value is Role {
  return ["student", "lecturer", "admin", "bursar", "librarian"].includes(value);
}

function fullName(user: User): string {
  return [user.first_name, user.middle_name, user.surname].filter(Boolean).join(" ");
}

function initials(user: User): string {
  return `${user.first_name?.charAt(0) ?? ""}${user.surname?.charAt(0) ?? ""}`.toUpperCase() || "CC";
}

function roleLabel(role: Role): string {
  return role === "admin" ? "Administrator" : role.charAt(0).toUpperCase() + role.slice(1);
}

function formatDate(value: string): string {
  if (!value) return "—";
  const date = new Date(value);
  return Number.isNaN(date.getTime())
    ? value
    : new Intl.DateTimeFormat(undefined, { dateStyle: "medium" }).format(date);
}

function formatAmount(value: number): string {
  return new Intl.NumberFormat(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 }).format(value);
}

function errorText(error: unknown): string {
  return error instanceof Error ? error.message : "Something went wrong. Please try again.";
}

async function fetchCurrentUser(): Promise<User> {
  const currentUser = await apiRequest<User>("/api/v1/auth/me");
  if (!isRole(currentUser.role)) {
    throw new Error("This account role is not supported by the portal.");
  }
  return currentUser;
}

function App() {
  const [user, setUser] = useState<User | null>(null);
  const [checkingSession, setCheckingSession] = useState(true);
  const [sessionError, setSessionError] = useState("");

  async function checkSession() {
    try {
      setUser(await fetchCurrentUser());
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) {
        setUser(null);
      } else {
        setSessionError(errorText(error));
      }
    } finally {
      setCheckingSession(false);
    }
  }

  useEffect(() => {
    let active = true;
    void fetchCurrentUser()
      .then((currentUser) => {
        if (active) setUser(currentUser);
      })
      .catch((error: unknown) => {
        if (!active) return;
        if (error instanceof ApiError && error.status === 401) {
          setUser(null);
        } else {
          setSessionError(errorText(error));
        }
      })
      .finally(() => {
        if (active) setCheckingSession(false);
      });
    return () => { active = false; };
  }, []);

  function retrySession() {
    setCheckingSession(true);
    setSessionError("");
    void checkSession();
  }

  async function signIn(identity: string, password: string): Promise<void> {
    await apiRequest("/api/v1/auth/login", {
      method: "POST",
      body: JSON.stringify({ id: identity, password }),
    });
    const currentUser = await apiRequest<User>("/api/v1/auth/me");
    if (!isRole(currentUser.role)) {
      throw new Error("This account role is not supported by the portal.");
    }
    setUser(currentUser);
  }

  async function signOut(): Promise<void> {
    await apiRequest("/api/v1/auth/logout", { method: "POST" });
    setUser(null);
  }

  if (checkingSession) {
    return <FullScreenMessage title="Connecting to CampusCore" detail="Checking your secure session…" />;
  }

  if (sessionError) {
    return (
      <FullScreenMessage
        title="CampusCore is temporarily unavailable"
        detail={sessionError}
        action={<button className="button button--primary" onClick={retrySession}>Try again</button>}
      />
    );
  }

  return user
    ? <Workspace user={user} onSignOut={signOut} />
    : <LoginScreen onSignIn={signIn} />;
}

function FullScreenMessage({
  title,
  detail,
  action,
}: {
  title: string;
  detail: string;
  action?: ReactNode;
}) {
  return (
    <main className="full-screen-message">
      <Brand />
      <div className="full-screen-message__panel">
        <span className="eyebrow">CampusCore portal</span>
        <h1>{title}</h1>
        <p>{detail}</p>
        {action}
      </div>
    </main>
  );
}

function Brand({ compact = false }: { compact?: boolean }) {
  return (
    <div className={`brand${compact ? " brand--compact" : ""}`}>
      <span className="brand__mark" aria-hidden="true">C</span>
      <span className="brand__copy">
        <strong>CampusCore</strong>
        {!compact && <small>Institution portal</small>}
      </span>
    </div>
  );
}

function LoginScreen({ onSignIn }: { onSignIn: (identity: string, password: string) => Promise<void> }) {
  const [identity, setIdentity] = useState("");
  const [password, setPassword] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setLoading(true);
    setError("");
    try {
      await onSignIn(identity.trim(), password);
    } catch (cause) {
      setError(errorText(cause));
    } finally {
      setLoading(false);
    }
  }

  return (
    <main className="login-page">
      <section className="login-aside" aria-label="CampusCore introduction">
        <Brand />
        <div className="login-aside__content">
          <span className="eyebrow eyebrow--light">One campus. One clear view.</span>
          <h1>Everything important, in one place.</h1>
          <p>Access the academic and campus services connected to your institutional account.</p>
        </div>
        <p className="login-aside__foot">A secure workspace for your campus community.</p>
      </section>
      <section className="login-main" aria-labelledby="login-heading">
        <div className="login-card">
          <div className="login-card__mobile-brand"><Brand compact /></div>
          <span className="eyebrow">Welcome back</span>
          <h2 id="login-heading">Sign in to your account</h2>
          <p className="muted">Use your institutional email or identification number.</p>
          {error && <div className="alert alert--error" role="alert">{error}</div>}
          <form className="form-stack" onSubmit={(event) => void submit(event)}>
            <label className="field">
              <span>Email or ID number</span>
              <input
                autoComplete="username"
                required
                value={identity}
                onChange={(event) => setIdentity(event.target.value)}
                placeholder="e.g. student@campus.edu"
              />
            </label>
            <label className="field">
              <span>Password</span>
              <input
                type="password"
                autoComplete="current-password"
                required
                value={password}
                onChange={(event) => setPassword(event.target.value)}
              />
            </label>
            <button className="button button--primary button--wide" type="submit" disabled={loading}>
              {loading ? "Signing in…" : "Sign in"}
            </button>
          </form>
          <p className="login-card__note">Your institution selects your access and available services.</p>
        </div>
        <footer className="login-footer">© {copyrightYear} CampusCore · Secure institutional access</footer>
      </section>
    </main>
  );
}

function pageRequest(
  role: Role,
  view: View,
  offset: number,
): { path: string; options?: RequestInit; paginated?: boolean } | null {
  const paged = (path: string) => ({
    path: `${path}?limit=50&offset=${offset}`,
    paginated: true,
  });
  if (role === "student") {
    switch (view) {
      case "overview":
      case "fees":
        return { path: "/api/v1/student/dashboard" };
      case "courses":
        return { path: "/api/v1/student/courses" };
      case "results":
        return paged("/api/v1/results/student");
      case "profile":
        return { path: "/api/v1/student/profile" };
      case "transcript":
        return { path: "/api/v1/student/transcript" };
      case "attendance":
        return paged("/api/v1/attendance/student");
      case "notifications":
        return paged("/api/v1/notifications");
      default:
        return null;
    }
  }
  if (role === "lecturer") {
    return view === "overview" || view === "attendance"
      ? paged("/api/v1/attendance/lecturer")
      : null;
  }
  if (role === "admin") {
    if (view === "overview" || view === "reports") {
      return { path: "/api/v1/reports/dashboard", options: { method: "POST", body: "{}" } };
    }
    if (view === "admissions") return { path: "/admission?limit=50&offset=0" };
    if (view === "catalogue") return { path: "/api/v1/courses" };
    if (view === "messaging") return { path: "/api/v1/notifications/settings/channels" };
  }
  if (role === "bursar" && (view === "overview" || view === "gateway")) {
    return { path: "/api/v1/payments/config" };
  }
  return null;
}

function Workspace({ user, onSignOut }: { user: User; onSignOut: () => Promise<void> }) {
  const [view, setView] = useState<View>("overview");
  const [pageOffset, setPageOffset] = useState(0);
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);
  const [refreshKey, setRefreshKey] = useState(0);
  const [pageResult, setPageResult] = useState<{ key: string; data: unknown } | null>(null);
  const [pageFailure, setPageFailure] = useState<{ key: string; error: string } | null>(null);
  const [flash, setFlash] = useState<{ type: "success" | "error"; text: string } | null>(null);
  const [pendingAction, setPendingAction] = useState<PendingAction | null>(null);
  const [signingOut, setSigningOut] = useState(false);
  const request = useMemo(() => pageRequest(user.role, view, pageOffset), [user.role, view, pageOffset]);
  const requestKey = `${user.role}:${view}:${request?.path ?? "unavailable"}:${refreshKey}`;

  useEffect(() => {
    let active = true;
    const controller = new AbortController();
    if (!request) {
      return () => { active = false; };
    }

    const options = { ...request.options, signal: controller.signal };
    const loadPage = request.paginated
      ? apiRequestPage<unknown>(request.path, options)
      : apiRequest<unknown>(request.path, options);
    void loadPage
      .then((result) => {
        if (active) setPageResult({ key: requestKey, data: result });
      })
      .catch((cause: unknown) => {
        if (active) setPageFailure({ key: requestKey, error: errorText(cause) });
      });

    return () => {
      active = false;
      controller.abort();
    };
  }, [request, requestKey]);

  function refresh() {
    setRefreshKey((key) => key + 1);
  }

  function navigateToView(nextView: View) {
    setPageOffset(0);
    setView(nextView);
  }

  async function mutate(path: string, options: RequestInit, successMessage: string): Promise<boolean> {
    setFlash(null);
    try {
      await apiRequest<unknown>(path, options);
      setFlash({ type: "success", text: successMessage });
      refresh();
      return true;
    } catch (cause) {
      setFlash({ type: "error", text: errorText(cause) });
      return false;
    }
  }

  async function signOut() {
    setSigningOut(true);
    setFlash(null);
    try {
      await onSignOut();
    } catch (cause) {
      setFlash({ type: "error", text: errorText(cause) });
    } finally {
      setSigningOut(false);
    }
  }

  const navItems = navigation[user.role];
  const page = titles[view];
  const loading = request !== null && pageResult?.key !== requestKey && pageFailure?.key !== requestKey;
  const pageData = pageResult?.key === requestKey ? pageResult.data : null;
  const pageError = pageFailure?.key === requestKey ? pageFailure.error : "";

  return (
    <div className="app-shell">
      <a className="skip-link" href="#main-content">Skip to content</a>
      {mobileMenuOpen && (
        <button
          className="sidebar-backdrop"
          aria-label="Close navigation menu"
          onClick={() => setMobileMenuOpen(false)}
        />
      )}
      <aside className={`sidebar${mobileMenuOpen ? " sidebar--open" : ""}`} aria-label="Main navigation">
        <div className="sidebar__brand"><Brand /></div>
        <div className="sidebar__institution">
          <span className="institution-dot" />
          <span>{roleLabel(user.role)} workspace</span>
        </div>
        <nav className="primary-nav">
          <span className="nav-section-label">Workspace</span>
          {navItems.map((item) => (
            <button
              key={item.id}
              className={`nav-link${view === item.id ? " nav-link--active" : ""}`}
              aria-current={view === item.id ? "page" : undefined}
              onClick={() => {
                navigateToView(item.id);
                setMobileMenuOpen(false);
                setFlash(null);
              }}
            >
              <span className="nav-link__icon" aria-hidden="true">{item.icon}</span>
              <span>{item.label}</span>
            </button>
          ))}
        </nav>
        <div className="sidebar__bottom">
          <div className="security-note">
            <span className="security-note__icon" aria-hidden="true">✓</span>
            <div><strong>Private workspace</strong><span>Your institution protects this session.</span></div>
          </div>
          <div className="sidebar-user">
            <span className="avatar">{initials(user)}</span>
            <span className="sidebar-user__copy">
              <strong>{fullName(user)}</strong>
              <small>{user.id}</small>
            </span>
          </div>
        </div>
      </aside>

      <div className="workspace">
        <header className="topbar">
          <div className="topbar__left">
            <button
              className="icon-button mobile-menu-button"
              aria-label={mobileMenuOpen ? "Close navigation" : "Open navigation"}
              aria-expanded={mobileMenuOpen}
              onClick={() => setMobileMenuOpen((open) => !open)}
            >
              <span aria-hidden="true">{mobileMenuOpen ? "×" : "☰"}</span>
            </button>
            <div className="breadcrumb"><span>CampusCore</span><span aria-hidden="true">/</span><strong>{page.title}</strong></div>
          </div>
          <div className="topbar__actions">
            <span className="role-chip">{roleLabel(user.role)}</span>
            <div className="topbar-user" aria-label={`Signed in as ${fullName(user)}`}>
              <span className="avatar avatar--small">{initials(user)}</span>
              <span className="topbar-user__name">{user.first_name}</span>
            </div>
            <button className="button button--quiet sign-out" onClick={() => void signOut()} disabled={signingOut}>
              {signingOut ? "Signing out…" : "Sign out"}
            </button>
          </div>
        </header>

        <main id="main-content" className="main-content">
          <div className="page-heading">
            <div>
              <span className="eyebrow">{roleLabel(user.role)} workspace</span>
              <h1>{view === "overview" ? `Good day, ${user.first_name}` : page.title}</h1>
              <p>{page.description}</p>
            </div>
            <div className="page-heading__date">{displayedDate}</div>
          </div>

          {flash && (
            <div className={`alert ${flash.type === "success" ? "alert--success" : "alert--error"}`} role={flash.type === "error" ? "alert" : "status"}>
              <span>{flash.text}</span>
              <button className="alert__close" aria-label="Dismiss message" onClick={() => setFlash(null)}>×</button>
            </div>
          )}

          {loading ? (
            <LoadingState />
          ) : pageError ? (
            <ErrorState message={pageError} onRetry={refresh} />
          ) : (
            <PageContent
              user={user}
              view={view}
              data={pageData}
              navigate={navigateToView}
              onPageChange={setPageOffset}
              mutate={mutate}
              setPendingAction={setPendingAction}
            />
          )}
        </main>
      </div>
      <ConfirmationDialog
        action={pendingAction}
        onCancel={() => setPendingAction(null)}
        onComplete={() => setPendingAction(null)}
        onRun={mutate}
      />
    </div>
  );
}

interface PendingAction {
  title: string;
  description: string;
  confirmLabel: string;
  tone?: "danger" | "primary";
  path: string;
  options: RequestInit;
  successMessage: string;
}

function ConfirmationDialog({
  action,
  onCancel,
  onComplete,
  onRun,
}: {
  action: PendingAction | null;
  onCancel: () => void;
  onComplete: () => void;
  onRun: (path: string, options: RequestInit, successMessage: string) => Promise<boolean>;
}) {
  const dialogRef = useRef<HTMLDialogElement>(null);
  const [working, setWorking] = useState(false);

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog) return;
    if (action && !dialog.open) dialog.showModal();
    if (!action && dialog.open) dialog.close();
  }, [action]);

  async function confirm() {
    if (!action) return;
    setWorking(true);
    const completed = await onRun(action.path, action.options, action.successMessage);
    setWorking(false);
    if (completed) onComplete();
  }

  return (
    <dialog
      className="confirm-dialog"
      ref={dialogRef}
      aria-labelledby="confirm-title"
      onCancel={(event) => {
        event.preventDefault();
        if (!working) onCancel();
      }}
    >
      {action && (
        <div className="confirm-dialog__content">
          <span className={`dialog-symbol${action.tone === "danger" ? " dialog-symbol--danger" : ""}`} aria-hidden="true">
            {action.tone === "danger" ? "!" : "?"}
          </span>
          <h2 id="confirm-title">{action.title}</h2>
          <p>{action.description}</p>
          <div className="confirm-dialog__actions">
            <button className="button button--secondary" type="button" onClick={onCancel} disabled={working}>Cancel</button>
            <button
              className={`button ${action.tone === "danger" ? "button--danger" : "button--primary"}`}
              type="button"
              onClick={() => void confirm()}
              disabled={working}
            >
              {working ? "Working…" : action.confirmLabel}
            </button>
          </div>
        </div>
      )}
    </dialog>
  );
}

function PageContent({
  user,
  view,
  data,
  navigate,
  onPageChange,
  mutate,
  setPendingAction,
}: {
  user: User;
  view: View;
  data: unknown;
  navigate: (view: View) => void;
  onPageChange: (offset: number) => void;
  mutate: (path: string, options: RequestInit, successMessage: string) => Promise<boolean>;
  setPendingAction: (action: PendingAction) => void;
}) {
  if (user.role === "student") {
    const dashboard = data as StudentDashboard | null;
    switch (view) {
      case "overview":
        return dashboard ? <StudentOverview data={dashboard} onNavigate={navigate} /> : <EmptyState title="Your overview is ready" detail="Your academic activity will appear here when available." />;
      case "profile":
        return <ProfileView
          user={data as User | null}
          onSave={(path, options, successMessage) => mutate(path, options, successMessage)}
        />;
      case "courses":
        return (
          <StudentCourses
            rows={asArray<Enrollment>(data)}
            onRegister={(payload) => mutate("/api/v1/student/courses/register", { method: "POST", body: JSON.stringify(payload) }, "Course registration submitted.")}
            onDrop={(row) => setPendingAction({
              title: "Drop this course?",
              description: `Your registration for ${row.course_code} in ${row.session} · ${row.semester} will be removed.`,
              confirmLabel: "Drop course",
              tone: "danger",
              path: `/api/v1/student/courses?course=${encodeURIComponent(row.course_code)}&session=${encodeURIComponent(row.session)}&semester=${encodeURIComponent(row.semester)}`,
              options: { method: "DELETE" },
              successMessage: `${row.course_code} was dropped.`,
            })}
          />
        );
      case "results":
        return <ResultsView rows={asArray<Result>(data)} page={asPage<Result>(data)} onPageChange={onPageChange} />;
      case "attendance":
        return <AttendanceView rows={asArray<Attendance>(data)} role="student" page={asPage<Attendance>(data)} onPageChange={onPageChange} />;
      case "transcript":
        return <TranscriptView data={data as TranscriptData | null} />;
      case "fees":
        return <FeesView invoices={dashboard?.outstanding_invoices ?? []} />;
      case "notifications":
        return (
          <NotificationsView
            rows={asArray<Notification>(data)}
            page={asPage<Notification>(data)}
            onPageChange={onPageChange}
            onRead={(id) => void mutate(`/api/v1/notifications/read?id=${id}`, { method: "POST" }, "Notification marked as read.")}
            onReadAll={() => void mutate("/api/v1/notifications/read-all", { method: "POST" }, "All notifications marked as read.")}
          />
        );
      case "support":
        return <SupportForm onSubmit={(payload) => mutate("/api/v1/student/support/tickets", { method: "POST", body: JSON.stringify(payload) }, "Your support request has been submitted.")} />;
      default:
        return <EmptyState title="This section is not available" detail="Choose another section from the navigation." />;
    }
  }

  if (user.role === "lecturer") {
    if (view === "overview") return <LecturerOverview rows={asArray<Attendance>(data)} page={asPage<Attendance>(data)} onPageChange={onPageChange} />;
    if (view === "attendance") return <AttendanceView rows={asArray<Attendance>(data)} role="lecturer" page={asPage<Attendance>(data)} onPageChange={onPageChange} />;
    if (view === "results") {
      return <ResultWorkflow onSubmit={(decision, payload) => {
        const path = decision === "advance" ? "/api/v1/faculty/results/advance" : "/api/v1/faculty/results/reject";
        const message = decision === "advance" ? "Result workflow advanced." : "Result workflow returned for correction.";
        return mutate(path, { method: "POST", body: JSON.stringify(payload) }, message);
      }} />;
    }
  }

  if (user.role === "admin") {
    if (view === "overview" || view === "reports") return <AdminOverview summary={data as DashboardSummary | null} />;
    if (view === "admissions") return <AdmissionsView rows={asArray<AdmissionApplication>(data)} />;
    if (view === "catalogue") {
      return (
        <CourseCatalogue
          rows={asArray<Course>(data)}
          onCreate={(payload) => mutate("/api/v1/courses/create", { method: "POST", body: JSON.stringify(payload) }, "Course added to the catalogue.")}
          onDelete={(course) => setPendingAction({
            title: "Delete this course?",
            description: `${course.code} · ${course.title} will be removed from the catalogue. This action may fail if records depend on the course.`,
            confirmLabel: "Delete course",
            tone: "danger",
            path: `/api/v1/courses/delete?code=${encodeURIComponent(course.code)}`,
            options: { method: "DELETE" },
            successMessage: `${course.code} was deleted.`,
          })}
        />
      );
    }
    if (view === "messaging") {
      return <ChannelSettings rows={asArray<ChannelConfig>(data)} onToggle={(row) => void mutate(
        "/api/v1/notifications/settings/channels",
        { method: "PUT", body: JSON.stringify({ channel: row.channel, provider_id: row.provider_id, enabled: !row.enabled }) },
        `${row.channel} channel ${row.enabled ? "disabled" : "enabled"}.`,
      )} />;
    }
  }

  if (user.role === "bursar") {
    if (view === "overview" || view === "gateway") {
      return <PaymentGatewayView config={data as PaymentConfig | null} onTest={() => void mutate("/api/v1/payments/config/test", { method: "POST" }, "Payment gateway connection is available.")} />;
    }
    if (view === "finance") {
      return <UnavailableFeature title="Finance reports are not connected yet" detail="This backend does not currently expose a bursar-scoped invoice ledger, payment history, or reconciliation report. No financial figures are shown here." />;
    }
  }

  if (user.role === "librarian") {
    return <UnavailableFeature title="Library services are not connected yet" detail="Your librarian workspace is ready, but the backend does not yet expose catalogue, circulation, or borrower APIs. CampusCore will show those records here once the library module is available." />;
  }

  return <EmptyState title="This section is not available" detail="Choose another section from the navigation." />;
}

interface TranscriptData {
  student_id: string;
  student_name: string;
  matric_number: string;
  department_name: string;
  faculty_name: string;
  cgpa: number;
  classification: string;
  generated_at: string;
  results: Array<{
    session: string;
    semester: string;
    level: number;
    gpa: number;
    total_units: number;
    courses: TranscriptCourse[];
  }>;
}

interface TranscriptCourse {
  course_code: string;
  course_title: string;
  credit_units: number;
  score: number;
  grade: string;
  grade_point: number;
  session: string;
  semester: string;
  level: number;
}

function asArray<T>(value: unknown): T[] {
  if (Array.isArray(value)) return value as T[];
  if (value && typeof value === "object" && "items" in value && Array.isArray(value.items)) {
    return value.items as T[];
  }
  return [];
}

function asPage<T>(value: unknown): ApiPage<T> | undefined {
  if (!value || typeof value !== "object" || !("items" in value)) return undefined;
  const page = value as Partial<ApiPage<T>>;
  if (
    !Array.isArray(page.items)
    || typeof page.limit !== "number"
    || typeof page.offset !== "number"
    || typeof page.hasMore !== "boolean"
  ) return undefined;
  return page as ApiPage<T>;
}

function StudentOverview({ data, onNavigate }: { data: StudentDashboard; onNavigate: (view: View) => void }) {
  const courses = data.registered_courses ?? [];
  const invoices = data.outstanding_invoices ?? [];
  const results = data.recent_results ?? [];
  const unread = Number(data.unread_notifications ?? (data.notifications ?? []).filter((item) => !item.is_read).length);
  const balance = invoices.reduce((sum, invoice) => sum + invoice.amount, 0);

  return (
    <div className="content-stack">
      <div className="welcome-panel">
        <div>
          <span className="eyebrow eyebrow--light">Your academic snapshot</span>
          <h2>Keep your semester moving.</h2>
          <p>Check your registration, results, and important campus updates from one place.</p>
        </div>
        <span className="welcome-panel__symbol" aria-hidden="true">CC</span>
      </div>
      <div className="metric-grid">
        <MetricCard label="Registered courses" value={courses.length} note="Across your available sessions" tone="blue" />
        <MetricCard label="Current CGPA" value={Number(data.cgpa ?? 0).toFixed(2)} note="Based on available results" tone="violet" />
        <MetricCard label="Outstanding fees" value={formatAmount(balance)} note={`${invoices.length} open invoice${invoices.length === 1 ? "" : "s"} · currency not provided`} tone="amber" />
        <MetricCard label="Unread updates" value={unread} note="Institutional notifications" tone="green" />
      </div>
      <section className="panel">
        <PanelHeading title="Recent results" action={<button className="text-button" onClick={() => onNavigate("results")}>View results <span aria-hidden="true">→</span></button>} />
        <DataTable<Result>
          rows={results.slice(0, 5)}
          columns={[
            { label: "Course", render: (row) => <strong>{row.course_code}</strong> },
            { label: "Session", render: (row) => row.session },
            { label: "Score", render: (row) => row.score.toFixed(1) },
            { label: "Grade", render: (row) => <span className="grade-pill">{row.grade || "Pending"}</span> },
          ]}
          keyOf={(row) => String(row.id)}
          searchText={(row) => `${row.course_code} ${row.session} ${row.grade}`}
          emptyTitle="No results yet"
          emptyDetail="Published results will appear here."
          caption="Recent academic results"
        />
      </section>
      <div className="two-column-grid">
        <section className="panel panel--compact">
          <PanelHeading title="Student profile" />
          <dl className="detail-list">
            <div><dt>Student ID</dt><dd>{data.profile?.id || "—"}</dd></div>
            <div><dt>Programme level</dt><dd>{data.profile?.level ? `${data.profile.level} level` : "Not set"}</dd></div>
            <div><dt>Email</dt><dd>{data.profile?.email || "—"}</dd></div>
          </dl>
        </section>
        <section className="panel panel--compact">
          <PanelHeading title="Quick access" />
          <div className="quick-links">
            <button onClick={() => onNavigate("courses")}><span aria-hidden="true">▤</span> Manage courses</button>
            <button onClick={() => onNavigate("fees")}><span aria-hidden="true">◇</span> View fee balance</button>
            <button onClick={() => onNavigate("notifications")}><span aria-hidden="true">◉</span> Open notifications</button>
          </div>
        </section>
      </div>
    </div>
  );
}

function MetricCard({ label, value, note, tone }: { label: string; value: ReactNode; note: string; tone: string }) {
  return (
    <article className={`metric-card metric-card--${tone}`}>
      <span className="metric-card__label">{label}</span>
      <strong className="metric-card__value">{value}</strong>
      <span className="metric-card__note">{note}</span>
    </article>
  );
}

function PanelHeading({ title, action }: { title: string; action?: ReactNode }) {
  return <div className="panel-heading"><h2>{title}</h2>{action}</div>;
}

function ServerPageNavigation<T>({
  page,
  onPageChange,
}: {
  page: ApiPage<T>;
  onPageChange: (offset: number) => void;
}) {
  const pageNumber = Math.floor(page.offset / page.limit) + 1;
  return (
    <div className="table-pagination" aria-label="Server pagination">
      <span>Records page {pageNumber}</span>
      <div>
        <button
          className="button button--small button--secondary"
          onClick={() => onPageChange(Math.max(0, page.offset - page.limit))}
          disabled={page.offset === 0}
        >
          Previous records
        </button>
        <button
          className="button button--small button--secondary"
          onClick={() => onPageChange(page.offset + page.limit)}
          disabled={!page.hasMore}
        >
          More records
        </button>
      </div>
    </div>
  );
}

function DataTable<T>({
  rows,
  columns,
  keyOf,
  searchText,
  emptyTitle,
  emptyDetail,
  caption,
}: {
  rows: T[];
  columns: Column<T>[];
  keyOf: (row: T) => string;
  searchText: (row: T) => string;
  emptyTitle: string;
  emptyDetail: string;
  caption: string;
}) {
  const [query, setQuery] = useState("");
  const [page, setPage] = useState(0);
  const pageSize = 6;
  const filtered = useMemo(() => {
    const needle = query.trim().toLocaleLowerCase();
    return needle ? rows.filter((row) => searchText(row).toLocaleLowerCase().includes(needle)) : rows;
  }, [query, rows, searchText]);
  const pageCount = Math.max(1, Math.ceil(filtered.length / pageSize));
  const currentPage = Math.min(page, pageCount - 1);
  const visible = filtered.slice(currentPage * pageSize, (currentPage + 1) * pageSize);

  return (
    <div className="data-table">
      <div className="table-toolbar">
        <label className="search-field">
          <span className="search-field__icon" aria-hidden="true">⌕</span>
          <span className="sr-only">Search {caption.toLowerCase()}</span>
          <input
            value={query}
            onChange={(event) => {
              setQuery(event.target.value);
              setPage(0);
            }}
            placeholder={`Search ${caption.toLowerCase()}`}
          />
        </label>
        <span className="table-count">{filtered.length} {filtered.length === 1 ? "record" : "records"}</span>
      </div>
      {visible.length === 0 ? (
        <EmptyState title={query ? "No matching records" : emptyTitle} detail={query ? "Try a different search term." : emptyDetail} compact />
      ) : (
        <>
          <div className="table-scroll">
            <table>
              <caption className="sr-only">{caption}</caption>
              <thead><tr>{columns.map((column) => <th scope="col" key={column.label}>{column.label}</th>)}</tr></thead>
              <tbody>
                {visible.map((row) => (
                  <tr key={keyOf(row)}>
                    {columns.map((column) => (
                      <td data-label={column.label} key={column.label}>{column.render(row)}</td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <div className="table-pagination" aria-label="Table pagination">
            <span>Page {currentPage + 1} of {pageCount}</span>
            <div>
              <button className="button button--small button--secondary" onClick={() => setPage((value) => Math.max(0, value - 1))} disabled={currentPage === 0}>Previous</button>
              <button className="button button--small button--secondary" onClick={() => setPage((value) => Math.min(pageCount - 1, value + 1))} disabled={currentPage >= pageCount - 1}>Next</button>
            </div>
          </div>
        </>
      )}
    </div>
  );
}

function StudentCourses({
  rows,
  onRegister,
  onDrop,
}: {
  rows: Enrollment[];
  onRegister: (payload: { course_code: string; session: string; semester: string }) => Promise<boolean>;
  onDrop: (row: Enrollment) => void;
}) {
  const [submitting, setSubmitting] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const values = new FormData(form);
    const payload = {
      course_code: String(values.get("course_code") ?? "").trim().toUpperCase(),
      session: String(values.get("session") ?? "").trim(),
      semester: String(values.get("semester") ?? "").trim(),
    };
    setSubmitting(true);
    const success = await onRegister(payload);
    setSubmitting(false);
    if (success) form.reset();
  }

  const columns: Column<Enrollment>[] = [
    { label: "Course", render: (row) => <strong>{row.course_code}</strong> },
    { label: "Term", render: (row) => `${row.session} · ${row.semester}` },
    { label: "Credits", render: (row) => row.credit_units },
    { label: "Status", render: (row) => <StatusPill value={row.status} /> },
    { label: "Actions", render: (row) => <button className="button button--small button--danger-quiet" onClick={() => onDrop(row)}>Drop</button> },
  ];

  return (
    <div className="content-stack">
      <section className="panel">
        <PanelHeading title="Register for a course" />
        <p className="panel-intro">Registration is checked against course capacity, prerequisites, credit limits, and the active registration window.</p>
        <form className="form-grid form-grid--registration" onSubmit={(event) => void submit(event)}>
          <label className="field"><span>Course code</span><input name="course_code" autoComplete="off" maxLength={20} required placeholder="e.g. CSC401" /></label>
          <label className="field"><span>Academic session</span><input name="session" maxLength={20} required placeholder="e.g. 2025/2026" /></label>
          <label className="field"><span>Semester</span><select name="semester" required defaultValue=""><option value="" disabled>Select semester</option><option>First</option><option>Second</option></select></label>
          <button className="button button--primary form-grid__submit" type="submit" disabled={submitting}>{submitting ? "Submitting…" : "Register course"}</button>
        </form>
      </section>
      <section className="panel">
        <PanelHeading title="Your registrations" />
        <DataTable
          rows={rows}
          columns={columns}
          keyOf={(row) => String(row.id || `${row.course_code}-${row.session}-${row.semester}`)}
          searchText={(row) => `${row.course_code} ${row.session} ${row.semester} ${row.status}`}
          emptyTitle="No course registrations"
          emptyDetail="Courses you register for will appear here."
          caption="Course registrations"
        />
      </section>
    </div>
  );
}

function ResultsView({
  rows,
  page,
  onPageChange,
}: {
  rows: Result[];
  page?: ApiPage<Result>;
  onPageChange: (offset: number) => void;
}) {
  const columns: Column<Result>[] = [
    { label: "Course", render: (row) => <strong>{row.course_code}</strong> },
    { label: "Session", render: (row) => row.session },
    { label: "Semester", render: (row) => row.semester },
    { label: "Score", render: (row) => row.score.toFixed(1) },
    { label: "Grade", render: (row) => <span className="grade-pill">{row.grade || "Pending"}</span> },
    { label: "Approval", render: (row) => <StatusPill value={row.approved ? "published" : "pending"} /> },
  ];
  return (
    <section className="panel">
      <PanelHeading title="Academic results" />
      <DataTable key={page?.offset ?? 0} rows={rows} columns={columns} keyOf={(row) => String(row.id)} searchText={(row) => `${row.course_code} ${row.session} ${row.semester} ${row.grade}`} emptyTitle="No results available" emptyDetail="Published course results will appear here." caption="Academic results" />
      {page && <ServerPageNavigation page={page} onPageChange={onPageChange} />}
    </section>
  );
}

function AttendanceView({
  rows,
  role,
  page,
  onPageChange,
}: {
  rows: Attendance[];
  role: "student" | "lecturer";
  page?: ApiPage<Attendance>;
  onPageChange: (offset: number) => void;
}) {
  const columns: Column<Attendance>[] = [
    { label: "Course", render: (row) => <strong>{row.course_code}</strong> },
    ...(role === "lecturer" ? [{ label: "Student", render: (row: Attendance) => row.student_id } satisfies Column<Attendance>] : []),
    { label: "Date", render: (row) => formatDate(row.class_date) },
    { label: "Session", render: (row) => `${row.session} · ${row.semester}` },
    { label: "Status", render: (row) => <StatusPill value={row.status} /> },
  ];
  return (
    <div className="content-stack">
      {role === "lecturer" && <div className="notice notice--info"><strong>Attendance records</strong><span>Course assignments and class lists are not yet exposed through the lecturer API. These are the attendance records associated with your account.</span></div>}
      <section className="panel">
        <PanelHeading title={role === "student" ? "Your attendance history" : "Recorded attendance"} />
        <DataTable key={page?.offset ?? 0} rows={rows} columns={columns} keyOf={(row) => String(row.id)} searchText={(row) => `${row.course_code} ${row.student_id} ${row.status} ${row.session}`} emptyTitle="No attendance records" emptyDetail="Attendance records will appear here when they are available." caption="Attendance records" />
        {page && <ServerPageNavigation page={page} onPageChange={onPageChange} />}
      </section>
    </div>
  );
}

function TranscriptView({ data }: { data: TranscriptData | null }) {
  if (!data) return <EmptyState title="Transcript unavailable" detail="A transcript could not be loaded for this account." />;
  const courses = data.results?.flatMap((term) => term.courses.map((course) => ({ ...course, level: term.level }))) ?? [];
  return (
    <div className="content-stack transcript-print">
      <section className="panel transcript-header">
        <div>
          <span className="eyebrow">Unofficial transcript preview</span>
          <h2>{data.student_name || "Student academic record"}</h2>
          <p>{data.matric_number} · {data.department_name || "Department not set"} · {data.faculty_name || "Faculty not set"}</p>
        </div>
        <button className="button button--secondary print-hide" onClick={() => window.print()}>Print / Save PDF</button>
      </section>
      <div className="metric-grid metric-grid--two">
        <MetricCard label="Cumulative GPA" value={Number(data.cgpa ?? 0).toFixed(2)} note="As calculated by the academic record" tone="violet" />
        <MetricCard label="Classification" value={data.classification || "Not available"} note={`Generated ${formatDate(data.generated_at)}`} tone="blue" />
      </div>
      <section className="panel">
        <PanelHeading title="Course history" />
        <DataTable<TranscriptCourse> rows={courses} columns={[
          { label: "Course", render: (row) => <strong>{row.course_code}</strong> },
          { label: "Title", render: (row) => row.course_title },
          { label: "Level", render: (row) => row.level },
          { label: "Session", render: (row) => `${row.session} · ${row.semester}` },
          { label: "Credits", render: (row) => row.credit_units },
          { label: "Grade", render: (row) => <span className="grade-pill">{row.grade}</span> },
        ]} keyOf={(row) => `${row.course_code}-${row.session}-${row.semester}`} searchText={(row) => `${row.course_code} ${row.session} ${row.semester}`} emptyTitle="No transcript entries" emptyDetail="Academic results will appear once they are available." caption="Transcript course history" />
      </section>
      <p className="document-disclaimer">This is an unofficial on-screen preview. It is not a certified transcript or a digitally verifiable credential.</p>
    </div>
  );
}

function FeesView({ invoices }: { invoices: Invoice[] }) {
  const columns: Column<Invoice>[] = [
    { label: "Invoice", render: (row) => <strong>{row.invoice_number}</strong> },
    { label: "Fee type", render: (row) => row.fee_type.replaceAll("_", " ") },
    { label: "Session", render: (row) => row.session },
    { label: "Due date", render: (row) => formatDate(row.due_date) },
    { label: "Amount", render: (row) => formatAmount(row.amount) },
    { label: "Status", render: (row) => <StatusPill value={row.status} /> },
  ];
  return (
    <div className="content-stack">
      <div className="notice notice--info"><strong>Payment history</strong><span>The student API currently provides outstanding invoices only; payment history and downloadable receipts are not yet available. Currency is not included in the invoice response.</span></div>
      <section className="panel">
        <PanelHeading title="Outstanding invoices" />
        <DataTable rows={invoices} columns={columns} keyOf={(row) => String(row.id)} searchText={(row) => `${row.invoice_number} ${row.fee_type} ${row.session} ${row.status}`} emptyTitle="You have no outstanding invoices" emptyDetail="If an invoice becomes due, it will appear here." caption="Outstanding invoices" />
      </section>
    </div>
  );
}

function NotificationsView({
  rows,
  page,
  onPageChange,
  onRead,
  onReadAll,
}: {
  rows: Notification[];
  page?: ApiPage<Notification>;
  onPageChange: (offset: number) => void;
  onRead: (id: number) => void;
  onReadAll: () => void;
}) {
  const unread = rows.filter((row) => !row.is_read).length;
  const columns: Column<Notification>[] = [
    { label: "Update", render: (row) => <div className="notification-cell"><strong>{row.title}</strong><span>{row.message}</span></div> },
    { label: "Category", render: (row) => row.type.replaceAll("_", " ") },
    { label: "Received", render: (row) => formatDate(row.created_at) },
    { label: "Status", render: (row) => <StatusPill value={row.is_read ? "read" : "unread"} /> },
    { label: "Action", render: (row) => !row.is_read ? <button className="text-button" onClick={() => onRead(row.id)}>Mark read</button> : <span className="muted">—</span> },
  ];
  return (
    <section className="panel">
      <PanelHeading title="Your notifications" action={unread > 0 || page?.hasMore ? <button className="text-button" onClick={onReadAll}>Mark all read</button> : undefined} />
      <DataTable key={page?.offset ?? 0} rows={rows} columns={columns} keyOf={(row) => String(row.id)} searchText={(row) => `${row.title} ${row.message} ${row.type}`} emptyTitle="You're all caught up" emptyDetail="Institution updates will appear here." caption="Notifications" />
      {page && <ServerPageNavigation page={page} onPageChange={onPageChange} />}
    </section>
  );
}

function SupportForm({ onSubmit }: { onSubmit: (payload: { category: string; subject: string; message: string }) => Promise<boolean> }) {
  const [submitting, setSubmitting] = useState(false);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSubmitting(true);
    const form = event.currentTarget;
    const values = new FormData(form);
    const success = await onSubmit({
      category: String(values.get("category") ?? ""),
      subject: String(values.get("subject") ?? "").trim(),
      message: String(values.get("message") ?? "").trim(),
    });
    setSubmitting(false);
    if (success) {
      form.reset();
    }
  }
  return (
    <div className="two-column-grid support-layout">
      <section className="panel">
        <PanelHeading title="Submit a support request" />
        <p className="panel-intro">Please avoid including passwords, payment card information, or other sensitive credentials.</p>
        <form className="form-stack" onSubmit={(event) => void submit(event)}>
          <label className="field"><span>Request category</span><select name="category" required defaultValue=""><option value="" disabled>Select a category</option><option value="registration">Course registration</option><option value="fees">Fees and payments</option><option value="biodata">Profile information</option><option value="general">General support</option></select></label>
          <label className="field"><span>Subject</span><input name="subject" required maxLength={150} /></label>
          <label className="field"><span>How can we help?</span><textarea name="message" rows={5} required maxLength={4000} /></label>
          <button className="button button--primary" type="submit" disabled={submitting}>{submitting ? "Submitting…" : "Submit request"}</button>
        </form>
      </section>
      <aside className="panel support-aside">
        <span className="support-aside__icon" aria-hidden="true">?</span>
        <h2>We’re here to help</h2>
        <p>Describe the issue clearly and include the relevant course or invoice reference where appropriate.</p>
        <div className="notice notice--subtle"><strong>Request tracking</strong><span>This portal can submit requests. A ticket history and status page are not yet connected.</span></div>
      </aside>
    </div>
  );
}

function LecturerOverview({
  rows,
  page,
  onPageChange,
}: {
  rows: Attendance[];
  page?: ApiPage<Attendance>;
  onPageChange: (offset: number) => void;
}) {
  const present = rows.filter((row) => row.status.toLowerCase() === "present").length;
  const attendanceRate = rows.length ? Math.round((present / rows.length) * 100) : 0;
  return (
    <div className="content-stack">
      <div className="metric-grid metric-grid--three">
        <MetricCard label="Attendance records" value={rows.length} note="On this records page" tone="blue" />
        <MetricCard label="Marked present" value={present} note="On this records page" tone="green" />
        <MetricCard label="Present share" value={`${attendanceRate}%`} note="Of records on this page" tone="violet" />
      </div>
      <div className="notice notice--info"><strong>Course workspace</strong><span>Course assignments and class lists are not yet exposed through the lecturer API. Attendance records are available below.</span></div>
      <AttendanceView rows={rows} role="lecturer" page={page} onPageChange={onPageChange} />
    </div>
  );
}

function ResultWorkflow({ onSubmit }: { onSubmit: (decision: "advance" | "reject", payload: { course_code: string; remarks?: string }) => Promise<boolean> }) {
  const [courseCode, setCourseCode] = useState("");
  const [remarks, setRemarks] = useState("");
  const [decision, setDecision] = useState<"advance" | "reject">("advance");
  const [working, setWorking] = useState(false);
  const [confirm, setConfirm] = useState(false);
  const [error, setError] = useState("");

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    if (decision === "reject" && remarks.trim().length < 5) {
      setError("Add a short reason before returning a result for correction.");
      return;
    }
    setConfirm(true);
  }

  async function confirmDecision() {
    setWorking(true);
    const success = await onSubmit(decision, { course_code: courseCode.trim().toUpperCase(), remarks: remarks.trim() });
    setWorking(false);
    if (success) {
      setCourseCode("");
      setRemarks("");
      setConfirm(false);
    }
  }

  return (
    <div className="content-stack">
      <div className="notice notice--warning"><strong>Review carefully</strong><span>This changes a result workflow. The API does not provide a queue of pending courses, so confirm the course code against your institution’s approved workflow before continuing.</span></div>
      <section className="panel workflow-panel">
        <PanelHeading title="Process a result submission" />
        {error && <div className="alert alert--error" role="alert">{error}</div>}
        <form className="form-stack form-stack--narrow" onSubmit={(event) => void submit(event)}>
          <label className="field"><span>Course code</span><input required maxLength={20} value={courseCode} onChange={(event) => setCourseCode(event.target.value)} placeholder="e.g. CSC401" /></label>
          <label className="field"><span>Workflow action</span><select value={decision} onChange={(event) => setDecision(event.target.value as "advance" | "reject")}><option value="advance">Advance for next review</option><option value="reject">Return for correction</option></select></label>
          {decision === "reject" && <label className="field"><span>Reason for return</span><textarea required minLength={5} rows={4} value={remarks} onChange={(event) => setRemarks(event.target.value)} /></label>}
          <button className="button button--primary" type="submit">Review action</button>
        </form>
      </section>
      {confirm && (
        <div className="inline-confirm" role="alertdialog" aria-labelledby="workflow-confirm-title" aria-describedby="workflow-confirm-description">
          <div>
            <h2 id="workflow-confirm-title">Confirm workflow change</h2>
            <p id="workflow-confirm-description">{decision === "advance" ? "Advance" : "Return"} results for {courseCode.toUpperCase()}?</p>
          </div>
          <div className="inline-confirm__actions">
            <button className="button button--secondary" onClick={() => setConfirm(false)} disabled={working}>Cancel</button>
            <button className={`button ${decision === "reject" ? "button--danger" : "button--primary"}`} onClick={() => void confirmDecision()} disabled={working}>{working ? "Saving…" : "Confirm"}</button>
          </div>
        </div>
      )}
    </div>
  );
}

function AdminOverview({ summary }: { summary: DashboardSummary | null }) {
  if (!summary) return <EmptyState title="Report data unavailable" detail="The reporting service did not return a summary." />;
  if (
    !summary.total_students &&
    !summary.total_applicants &&
    !summary.total_departments &&
    !summary.total_courses
  ) {
    return <EmptyState title="Analytics are not available yet" detail="The reporting API has not returned populated aggregate metrics. No zero-value totals are shown as measured results." />;
  }
  return (
    <div className="content-stack">
      <div className="metric-grid">
        <MetricCard label="Students" value={summary.total_students ?? 0} note="Active institution records" tone="blue" />
        <MetricCard label="Applicants" value={summary.total_applicants ?? 0} note="Admission applications" tone="violet" />
        <MetricCard label="Departments" value={summary.total_departments ?? 0} note="Institution structure" tone="green" />
        <MetricCard label="Courses" value={summary.total_courses ?? 0} note="Course catalogue" tone="amber" />
      </div>
      <section className="panel admin-focus">
        <span className="eyebrow">Operations</span>
        <h2>Keep institutional work moving.</h2>
        <p>Use the catalogue and reports to review current institution records. Admission workflow analytics and financial reporting are not yet complete in the reporting API.</p>
      </section>
    </div>
  );
}

function AdmissionsView({ rows }: { rows: AdmissionApplication[] }) {
  const columns: Column<AdmissionApplication>[] = [
    { label: "Application", render: (row) => <strong>{row.application_no}</strong> },
    { label: "Applicant", render: (row) => <span>{row.applicant_name || row.email}</span> },
    { label: "Programme", render: (row) => row.programme || "—" },
    { label: "Session", render: (row) => row.session },
    { label: "Status", render: (row) => <StatusPill value={row.status} /> },
    { label: "Submitted", render: (row) => formatDate(row.created_at) },
  ];
  return (
    <div className="content-stack">
      <div className="notice notice--info"><strong>Application review</strong><span>This list is read-only in the current frontend. Document verification, offer issuance, and application review actions remain available through the secured API but are not yet surfaced here.</span></div>
      <section className="panel">
        <PanelHeading title="Recent applications" />
        <DataTable rows={rows} columns={columns} keyOf={(row) => String(row.id)} searchText={(row) => `${row.application_no} ${row.applicant_name} ${row.email} ${row.programme} ${row.status}`} emptyTitle="No applications found" emptyDetail="New institutional applications will appear here." caption="Admission applications" />
      </section>
    </div>
  );
}

function CourseCatalogue({
  rows,
  onCreate,
  onDelete,
}: {
  rows: Course[];
  onCreate: (payload: Course) => Promise<boolean>;
  onDelete: (course: Course) => void;
}) {
  const [showForm, setShowForm] = useState(false);
  const [saving, setSaving] = useState(false);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const values = new FormData(form);
    const payload: Course = {
      code: String(values.get("code") ?? "").trim().toUpperCase(),
      title: String(values.get("title") ?? "").trim(),
      description: String(values.get("description") ?? "").trim(),
      credit_units: Number(values.get("credit_units")),
      department_id: Number(values.get("department_id")),
      level: Number(values.get("level")),
      semester: String(values.get("semester") ?? ""),
      max_capacity: Number(values.get("max_capacity")),
      current_enrolled: 0,
      is_active: true,
    };
    setSaving(true);
    const success = await onCreate(payload);
    setSaving(false);
    if (success) {
      form.reset();
      setShowForm(false);
    }
  }
  const columns: Column<Course>[] = [
    { label: "Course", render: (row) => <div><strong>{row.code}</strong><span className="cell-secondary">{row.title}</span></div> },
    { label: "Department", render: (row) => row.department_id },
    { label: "Level", render: (row) => `${row.level} level` },
    { label: "Credits", render: (row) => row.credit_units },
    { label: "Capacity", render: (row) => `${row.current_enrolled} / ${row.max_capacity}` },
    { label: "Status", render: (row) => <StatusPill value={row.is_active ? "active" : "inactive"} /> },
    { label: "Action", render: (row) => <button className="button button--small button--danger-quiet" onClick={() => onDelete(row)}>Delete</button> },
  ];
  return (
    <div className="content-stack">
      <section className="panel">
        <PanelHeading title="Course catalogue" action={<button className="button button--primary button--small" onClick={() => setShowForm((open) => !open)}>{showForm ? "Close form" : "Add course"}</button>} />
        {showForm && (
          <form className="course-create-form" onSubmit={(event) => void submit(event)}>
            <label className="field"><span>Course code</span><input name="code" required maxLength={20} /></label>
            <label className="field"><span>Course title</span><input name="title" required maxLength={150} /></label>
            <label className="field"><span>Department ID</span><input name="department_id" type="number" min={1} required /></label>
            <label className="field"><span>Level</span><input name="level" type="number" min={100} step={100} required /></label>
            <label className="field"><span>Credit units</span><input name="credit_units" type="number" min={1} max={30} required /></label>
            <label className="field"><span>Maximum capacity</span><input name="max_capacity" type="number" min={1} required /></label>
            <label className="field"><span>Semester</span><select name="semester" required defaultValue=""><option value="" disabled>Select semester</option><option>First</option><option>Second</option></select></label>
            <label className="field field--wide"><span>Description <small>(optional)</small></span><textarea name="description" rows={2} maxLength={1000} /></label>
            <button className="button button--primary" type="submit" disabled={saving}>{saving ? "Saving…" : "Create course"}</button>
          </form>
        )}
        <DataTable rows={rows} columns={columns} keyOf={(row) => row.code} searchText={(row) => `${row.code} ${row.title} ${row.department_id} ${row.level}`} emptyTitle="No courses in the catalogue" emptyDetail="Add a course to start building the catalogue." caption="Course catalogue" />
      </section>
    </div>
  );
}

function ChannelSettings({ rows, onToggle }: { rows: ChannelConfig[]; onToggle: (row: ChannelConfig) => void }) {
  const configured = new Map(rows.map((row) => [row.channel, row]));
  return (
    <div className="content-stack">
      <div className="notice notice--info"><strong>Channel credentials</strong><span>Delivery credentials are managed by deployment configuration and are never shown in this screen. A channel can only be enabled when its sender is configured.</span></div>
      <div className="channel-grid">
        {["email", "sms"].map((channel) => {
          const item = configured.get(channel);
          return (
            <section className="panel channel-card" key={channel}>
              <div className="channel-card__top"><span className={`channel-mark channel-mark--${channel}`}>{channel === "email" ? "@" : "SMS"}</span><StatusPill value={item?.enabled ? "enabled" : "disabled"} /></div>
              <h2>{channel === "email" ? "Email delivery" : "Text messaging"}</h2>
              <p>{channel === "email" ? "Send account and academic updates to institutional email addresses." : "Send short, time-sensitive alerts to verified phone numbers."}</p>
              <button className={item?.enabled ? "button button--secondary" : "button button--primary"} disabled={!item} onClick={() => item && onToggle(item)}>
                {item ? (item.enabled ? "Disable channel" : "Enable channel") : "No channel configuration"}
              </button>
            </section>
          );
        })}
      </div>
    </div>
  );
}

function PaymentGatewayView({ config, onTest }: { config: PaymentConfig | null; onTest: () => void }) {
  if (!config) return <EmptyState title="Gateway status unavailable" detail="Payment configuration could not be loaded." />;
  return (
    <div className="content-stack">
      <div className="notice notice--info"><strong>Credential protection</strong><span>Secret values are intentionally never returned by the API or displayed here.</span></div>
      <section className="panel gateway-panel">
        <PanelHeading title="Institution payment integration" />
        <div className="gateway-status">
          <div className="gateway-status__icon" aria-hidden="true">⇄</div>
          <div><strong>{config.provider || "No provider selected"}</strong><span>{config.environment || "Integration not configured"}</span></div>
          <StatusPill value={config.enabled ? "enabled" : "disabled"} />
        </div>
        <dl className="detail-list detail-list--grid">
          <div><dt>Secret stored</dt><dd>{config.secret_stored ? "Yes · hidden" : "Not configured"}</dd></div>
          <div><dt>Supported currencies</dt><dd>{config.currencies?.join(", ") || "Not set"}</dd></div>
          <div><dt>Payment methods</dt><dd>{config.payment_methods?.join(", ") || "Not set"}</dd></div>
          <div><dt>Last updated</dt><dd>{formatDate(config.updated_at)}</dd></div>
        </dl>
        <button className="button button--primary" onClick={onTest} disabled={!config.enabled}>Test connection</button>
      </section>
      <div className="notice notice--subtle"><strong>Finance records</strong><span>Invoice balances and payment history are not currently exposed through a bursar reporting endpoint.</span></div>
    </div>
  );
}

function ProfileView({ user, onSave }: { user: User | null; onSave: (path: string, options: RequestInit, successMessage: string) => Promise<boolean> }) {
  const [saving, setSaving] = useState(false);

  if (!user) {
    return <EmptyState title="Profile unavailable" detail="Your institutional profile could not be loaded." />;
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const values = new FormData(form);
    setSaving(true);
    await onSave("/api/v1/student/profile/update", {
      method: "PUT",
      body: JSON.stringify({
        first_name: String(values.get("first_name") ?? "").trim(),
        middle_name: String(values.get("middle_name") ?? "").trim(),
        surname: String(values.get("surname") ?? "").trim(),
        email: String(values.get("email") ?? "").trim(),
        phone: String(values.get("phone") ?? "").trim(),
      }),
    }, "Your profile has been updated.");
    setSaving(false);
  }

  return (
    <div className="content-stack">
      <section className="panel">
        <PanelHeading title="Personal information" />
        <p className="panel-intro">Keep your institutional contact information current. Your student ID and access role are managed by your institution.</p>
        <form className="profile-form" onSubmit={(event) => void submit(event)}>
          <label className="field"><span>First name</span><input name="first_name" defaultValue={user.first_name} maxLength={100} required autoComplete="given-name" /></label>
          <label className="field"><span>Middle name <small>(optional)</small></span><input name="middle_name" defaultValue={user.middle_name ?? ""} maxLength={100} autoComplete="additional-name" /></label>
          <label className="field"><span>Last name</span><input name="surname" defaultValue={user.surname} maxLength={100} required autoComplete="family-name" /></label>
          <label className="field"><span>Institutional email</span><input name="email" type="email" defaultValue={user.email} maxLength={255} required autoComplete="email" /></label>
          <label className="field"><span>Phone number <small>(optional)</small></span><input name="phone" type="tel" defaultValue={user.phone ?? ""} maxLength={30} autoComplete="tel" /></label>
          <div className="profile-summary">
            <span className="avatar">{initials(user)}</span>
            <dl className="detail-list">
              <div><dt>Institution ID</dt><dd>{user.id}</dd></div>
              <div><dt>Access role</dt><dd>{roleLabel(user.role)}</dd></div>
            </dl>
          </div>
          <button className="button button--primary profile-form__submit" type="submit" disabled={saving}>{saving ? "Saving…" : "Save profile"}</button>
        </form>
      </section>
    </div>
  );
}

function UnavailableFeature({ title, detail }: { title: string; detail: string }) {
  return (
    <section className="unavailable-panel">
      <span className="unavailable-panel__icon" aria-hidden="true">◌</span>
      <span className="eyebrow">Module availability</span>
      <h2>{title}</h2>
      <p>{detail}</p>
      <span className="availability-badge"><span />Waiting for institutional service</span>
    </section>
  );
}

function StatusPill({ value }: { value: string }) {
  const normalized = value.toLowerCase().replaceAll(" ", "-");
  const tone = ["active", "enabled", "present", "published", "read", "approved", "successful", "paid"].includes(normalized)
    ? "positive"
    : ["pending", "unread", "processing"].includes(normalized)
      ? "warning"
      : ["rejected", "failed", "inactive", "disabled", "absent", "dead_letter"].includes(normalized)
        ? "negative"
        : "neutral";
  return <span className={`status-pill status-pill--${tone}`}>{value.replaceAll("_", " ")}</span>;
}

function LoadingState() {
  return (
    <div className="loading-state" role="status" aria-live="polite">
      <span className="spinner" aria-hidden="true" />
      <span>Loading your institutional data…</span>
    </div>
  );
}

function ErrorState({ message, onRetry }: { message: string; onRetry: () => void }) {
  return (
    <div className="state-card state-card--error" role="alert">
      <span className="state-card__icon" aria-hidden="true">!</span>
      <div><h2>We couldn’t load this section</h2><p>{message}</p></div>
      <button className="button button--secondary" onClick={onRetry}>Try again</button>
    </div>
  );
}

function EmptyState({ title, detail, compact = false }: { title: string; detail: string; compact?: boolean }) {
  return (
    <div className={`empty-state${compact ? " empty-state--compact" : ""}`}>
      <span className="empty-state__icon" aria-hidden="true">⌁</span>
      <strong>{title}</strong>
      <p>{detail}</p>
    </div>
  );
}

export default App;
