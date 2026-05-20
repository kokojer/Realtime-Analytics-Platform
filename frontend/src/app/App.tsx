import { useState } from 'react'
import { AppSection, AppShell } from '@/widgets/app-shell'
import { appSections } from './model/sections'
import './styles.css'

export function App() {
  const [section, setSection] = useState<AppSection>(AppSection.Analytics)
  const activeSection = appSections.find((item) => item.id === section) ?? appSections[0];

  return (
    <AppShell sections={appSections} activeSection={activeSection} onSectionChange={setSection}>
      {activeSection.render()}
    </AppShell>
  )
}
