import React, { useEffect, useState } from 'react'
import { AuthProvider, useAuth } from './context/AuthContext'
import Layout from './components/Layout'
import AuthPage from './pages/AuthPage'
import DashboardPage from './pages/DashboardPage'
import DataEntryPage from './pages/DataEntryPage'
import ClientsPage from './pages/ClientsPage'
import ServicesPage from './pages/ServicesPage'
import BillingPage from './pages/BillingPage'
import ReportsPage from './pages/ReportsPage'
import FeedbackPage from './pages/FeedbackPage'
import SettingsPage from './pages/SettingsPage'
import PublicFeedbackPage from './pages/PublicFeedbackPage'

function parseFeedbackToken(pathname) {
  if (pathname === '/feedback' || pathname === '/feedback/') return 'center'
  if (pathname.startsWith('/feedback/')) {
    return pathname.slice('/feedback/'.length).replace(/\/+$/, '') || 'center'
  }
  return null
}

function AppContent() {
  const { user, loading } = useAuth()
  const [feedbackToken, setFeedbackToken] = useState(() => parseFeedbackToken(window.location.pathname))
  const [activePage, setActivePage] = useState('dashboard')

  useEffect(() => {
    const onPopState = () => setFeedbackToken(parseFeedbackToken(window.location.pathname))
    window.addEventListener('popstate', onPopState)
    return () => window.removeEventListener('popstate', onPopState)
  }, [])

  if (feedbackToken) {
    return <PublicFeedbackPage token={feedbackToken} />
  }

  if (loading) {
    return (
      <div style={{ minHeight: '100vh', display: 'grid', placeItems: 'center', color: 'var(--ink-muted)' }}>
        Loading KReport desk...
      </div>
    )
  }

  if (!user) {
    return <AuthPage />
  }

  const renderPage = () => {
    switch (activePage) {
      case 'dashboard':
        return <DashboardPage onNavigate={setActivePage} />
      case 'entry':
        return <DataEntryPage onNavigate={setActivePage} />
      case 'clients':
        return <ClientsPage />
      case 'services':
        return <ServicesPage />
      case 'billing':
        return <BillingPage />
      case 'reports':
        return <ReportsPage />
      case 'feedback':
        return <FeedbackPage />
      case 'settings':
        return <SettingsPage />
      default:
        return <DashboardPage onNavigate={setActivePage} />
    }
  }

  return (
    <Layout activePage={activePage} onNavigate={setActivePage}>
      {renderPage()}
    </Layout>
  )
}

export default function App() {
  return (
    <AuthProvider>
      <AppContent />
    </AuthProvider>
  )
}
