import { Navigate, Route, Routes, useLocation, useNavigate } from 'react-router-dom'
import { AppShell } from '@/widgets/app-shell'
import { appSections } from './model/sections'
import './styles.css'

export function App() {
  const location = useLocation()
  const navigate = useNavigate()
  const activeSection = appSections.find((item) => location.pathname.startsWith(item.path)) ?? appSections[0]

  return (
    <AppShell sections={appSections} activeSection={activeSection} onSectionChange={(section) => navigate(section.path)}>
      <Routes>
        <Route path="/" element={<Navigate to={appSections[0].path} replace />} />
        {appSections.map((section) => (
          <Route key={section.id} path={`${section.path}/*`} element={section.render()} />
        ))}
        <Route path="*" element={<Navigate to={appSections[0].path} replace />} />
      </Routes>
    </AppShell>
  )
}
