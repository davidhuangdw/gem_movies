import { NavLink, Navigate, Route, Routes } from 'react-router-dom'
import { Award, Clapperboard, ListTodo, Settings } from 'lucide-react'
import MoviesPage from './features/movies/MoviesPage'
import AwardsPage from './features/awards/AwardsPage'
import TasksPage from './features/tasks/TasksPage'
import SettingsPage from './features/settings/SettingsPage'

const navItems = [
  { to: '/movies', label: 'Movies & Series', icon: Clapperboard },
  { to: '/awards', label: 'Awards', icon: Award },
  { to: '/tasks', label: 'Crawl Tasks', icon: ListTodo },
  { to: '/settings', label: 'Settings', icon: Settings },
]

export default function App() {
  return (
    <div className="min-h-screen bg-base-200/60">
      <div className="navbar sticky top-0 z-20 border-b border-base-300 bg-base-100/90 backdrop-blur px-4">
        <div className="mx-auto flex w-full max-w-6xl items-center justify-between">
          <div className="flex items-center gap-2 text-lg font-bold">
            <span className="flex h-8 w-8 items-center justify-center rounded-lg bg-warning text-warning-content">
              <Award className="h-5 w-5" />
            </span>
            Gem Movies
          </div>
          <div className="flex items-center gap-1">
            {navItems.map(({ to, label, icon: Icon }) => (
              <NavLink
                key={to}
                to={to}
                className={({ isActive }) => `btn btn-sm ${isActive ? 'btn-neutral' : 'btn-ghost'}`}
              >
                <Icon className="h-4 w-4" />
                {label}
              </NavLink>
            ))}
          </div>
        </div>
      </div>

      <main className="mx-auto max-w-6xl px-4 py-6">
        <Routes>
          <Route path="/movies" element={<MoviesPage />} />
          <Route path="/awards" element={<AwardsPage />} />
          <Route path="/tasks" element={<TasksPage />} />
          <Route path="/settings" element={<SettingsPage />} />
          <Route path="*" element={<Navigate to="/movies" replace />} />
        </Routes>
      </main>
    </div>
  )
}
