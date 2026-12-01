import { useId, useState, type FormEvent, type ReactNode } from "react";
import { Link, useNavigate, useSearchParams } from "react-router";
import { ApiError } from "../../api/client";
import { cx } from "../../lib/cx";
import { safeNext } from "../../lib/safeNext";
import { useAuth } from "./useAuth";
import { emailError, passwordError } from "./validation";
import { useDocumentTitle } from "../../hooks/useDocumentTitle";

type Mode = "login" | "register";

const copy: Record<Mode, { title: string; greeting: ReactNode; submit: string; switchText: string; switchLink: string; switchTo: string }> = {
  login: {
    title: "Sign in",
    greeting: (
      <>
        Hi there!
        <br />
        Good to see you.
      </>
    ),
    submit: "Sign in",
    switchText: "New here?",
    switchLink: "Create an account",
    switchTo: "/register",
  },
  register: {
    title: "Create an account",
    greeting: (
      <>
        Welcome!
        <br />
        Let&apos;s get you set up.
      </>
    ),
    submit: "Create account",
    switchText: "Already have an account?",
    switchLink: "Sign in",
    switchTo: "/login",
  },
};

/**
 * Login and register share one page, styled like Eneba's: a big greeting on the left and a
 * panel-coloured card on the right. After success we go to `next` (sanitised, see safeNext).
 */
export function AuthPage({ mode }: { mode: Mode }) {
  useDocumentTitle(mode === "login" ? "Sign in" : "Create account");
  const c = copy[mode];
  const [params] = useSearchParams();
  const next = safeNext(params.get("next"));
  const navigate = useNavigate();
  const { login, register } = useAuth();
  const mutation = mode === "login" ? login : register;

  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  // Errors show after the first submit (or after leaving a field), not while typing the first letter.
  const [touched, setTouched] = useState({ email: false, password: false });
  const [submitted, setSubmitted] = useState(false);

  const emailErr = emailError(email);
  // On login we only check it's non-empty: the rules apply to new passwords.
  const passwordErr = mode === "register" ? passwordError(password) : password ? null : "Enter your password";
  const show = (field: "email" | "password") => submitted || touched[field];

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    setSubmitted(true);
    if (emailErr || passwordErr) return;
    mutation.mutate(
      { email: email.trim(), password },
      { onSuccess: () => navigate(next, { replace: true }) },
    );
  }

  const serverError = mutation.error ? describeError(mutation.error) : null;
  const switchHref = next === "/" ? c.switchTo : `${c.switchTo}?next=${encodeURIComponent(next)}`;

  return (
    <div className="grid min-h-[calc(100vh-4rem)] items-center gap-10 py-10 md:grid-cols-[1fr_380px]">
      <p aria-hidden="true" className="hidden text-[clamp(2.5rem,5vw,4.5rem)] leading-[1.05] font-extrabold md:block">
        {c.greeting}
      </p>
      <div className="bg-panel p-8 shadow-xl">
        <h1 className="text-2xl font-bold">{c.title}</h1>
        <p className="mt-1 text-sm text-ink-soft">
          {c.switchText}{" "}
          <Link to={switchHref} className="inline-flex min-h-11 items-center font-bold text-buy hover:underline md:min-h-0">
            {c.switchLink}
          </Link>
        </p>

        <form noValidate onSubmit={onSubmit} className="mt-6 space-y-4">
          <Field
            label="Email"
            type="email"
            autoComplete="email"
            value={email}
            onChange={setEmail}
            onBlur={() => setTouched((t) => ({ ...t, email: true }))}
            error={show("email") ? emailErr : null}
          />
          <Field
            label="Password"
            type="password"
            autoComplete={mode === "login" ? "current-password" : "new-password"}
            value={password}
            onChange={setPassword}
            onBlur={() => setTouched((t) => ({ ...t, password: true }))}
            error={show("password") ? passwordErr : null}
            hint={mode === "register" ? "At least 8 characters" : undefined}
          />

          {serverError && (
            <p role="alert" className="rounded-control bg-region-local/15 px-3 py-2 text-sm font-semibold text-region-local">
              {serverError}
            </p>
          )}

          <button
            type="submit"
            disabled={mutation.isPending}
            className="h-11 w-full rounded-control bg-buy font-bold text-card hover:brightness-95 disabled:opacity-60"
          >
            {mutation.isPending ? "Please wait…" : c.submit}
          </button>
        </form>
        <p className="mt-6 text-xs text-ink-muted">
          Demo shop: no real purchases. Your password is stored only as a bcrypt hash.
        </p>
      </div>
    </div>
  );
}

function describeError(err: Error): string {
  if (err instanceof ApiError) {
    if (err.status === 429) return "Too many attempts. Wait a minute and try again.";
    if (err.status >= 500) return "Something went wrong on our side. Try again in a moment.";
    return err.message; // the API's message: "invalid email or password", duplicate email, …
  }
  return "Can't reach the server. Check your connection and try again.";
}

function Field({
  label,
  type,
  autoComplete,
  value,
  onChange,
  onBlur,
  error,
  hint,
}: {
  label: string;
  type: "email" | "password";
  autoComplete: string;
  value: string;
  onChange: (v: string) => void;
  onBlur: () => void;
  error: string | null;
  hint?: string;
}) {
  const id = useId();
  const msgId = `${id}-msg`;
  return (
    <div>
      <label htmlFor={id} className="mb-1.5 block text-sm font-bold">
        {label}
      </label>
      <input
        id={id}
        type={type}
        autoComplete={autoComplete}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        onBlur={onBlur}
        aria-invalid={error !== null}
        aria-describedby={error || hint ? msgId : undefined}
        className={cx(
          "h-12 w-full rounded-control border bg-raised px-4 text-sm placeholder:text-ink-placeholder focus:border-accent focus:outline-none",
          error ? "border-region-local" : "border-transparent",
        )}
      />
      {(error || hint) && (
        <p id={msgId} className={cx("mt-1.5 text-xs", error ? "font-semibold text-region-local" : "text-ink-soft")}>
          {error ?? hint}
        </p>
      )}
    </div>
  );
}
