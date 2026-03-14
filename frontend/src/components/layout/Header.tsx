import { Link } from "react-router-dom";

export function Header() {
  return (
    <header className="bg-white border-b border-gray-200 px-6 py-3 flex items-center justify-between">
      <Link to="/" className="text-xl font-semibold text-gray-900 no-underline">
        LLM Dashboard
      </Link>
      <nav className="flex gap-4">
        <Link
          to="/"
          className="text-sm text-gray-600 hover:text-gray-900 no-underline"
        >
          Dashboard
        </Link>
        <Link
          to="/conversations"
          className="text-sm text-gray-600 hover:text-gray-900 no-underline"
        >
          Conversations
        </Link>
        <Link
          to="/search"
          className="text-sm text-gray-600 hover:text-gray-900 no-underline"
        >
          Search
        </Link>
      </nav>
    </header>
  );
}
