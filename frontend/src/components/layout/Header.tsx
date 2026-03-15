import { NavLink } from "react-router-dom";

const links = [
  { to: "/", label: "Dashboard" },
  { to: "/conversations", label: "Conversations" },
  { to: "/search", label: "Search" },
  { to: "/reports", label: "Reports" },
];

export function Header() {
  return (
    <header className="sticky top-0 z-10 border-b border-stone-200/70 bg-white/80 px-6 py-4 backdrop-blur">
      <div className="mx-auto flex max-w-7xl items-center justify-between gap-4">
        <div>
          <p className="text-xs font-semibold uppercase tracking-[0.28em] text-stone-500">
            LLM chat intelligence
          </p>
          <NavLink to="/" className="mt-1 block text-2xl font-semibold text-stone-950 no-underline">
            LLM Chat Dashboard
          </NavLink>
        </div>
        <nav className="flex flex-wrap gap-2 rounded-full border border-stone-200 bg-stone-50 p-1">
          {links.map((link) => (
            <NavLink
              key={link.to}
              to={link.to}
              className={({ isActive }) =>
                `rounded-full px-4 py-2 text-sm font-medium no-underline transition ${
                  isActive
                    ? "bg-stone-950 text-white"
                    : "text-stone-600 hover:bg-white hover:text-stone-950"
                }`
              }
            >
              {link.label}
            </NavLink>
          ))}
        </nav>
      </div>
    </header>
  );
}
