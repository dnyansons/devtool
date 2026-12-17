import React, { useEffect, useState } from 'react'
import { AuthProvider, useAuth } from './context/AuthContext'
import Layout from './components/Layout'
import UpgradeGate from './components/UpgradeGate'
import AuthPage from './pages/AuthPage'
import DashboardPage from './pages/DashboardPage'
import BookingPage from './pages/BookingPage'
import CustomersPage from './pages/CustomersPage'
import ServicesPage from './pages/ServicesPage'
import BillingPage from './pages/BillingPage'
import StaffPage from './pages/StaffPage'
import ReportsPage from './pages/ReportsPage'
import SubscriptionPage from './pages/SubscriptionPage'
import ProfilePage from './pages/ProfilePage'
import AdminPage from './pages/AdminPage'
import LegalPage from './pages/LegalPage'

function parseLegalRoute(pathname) {
  if (pathname === '/privacy') return 'privacy'
  if (pathname === '/terms') return 'terms'
  if (pathname === '/refund-policy') return 'refund-policy'
  return null
}

function AppContent() {
  const { salon, loading, isExpired, hasModule } = useAuth()
  const [isAdminRoute, setIsAdminRoute] = useState(() => window.location.pathname.startsWith('/admin'))
  const [legalDoc, setLegalDoc] = useState(() => parseLegalRoute(window.location.pathname))
  const [activePage, setActivePage] = useState('dashboard')
  const [pendingBillAppt, setPendingBillAppt] = useState(null)

  useEffect(() => {
    const onPopState = () => {
      setIsAdminRoute(window.location.pathname.startsWith('/admin'))
      setLegalDoc(parseLegalRoute(window.location.pathname))
    }
    window.addEventListener('popstate', onPopState)
    return () => window.removeEventListener('popstate', onPopState)
  }, [])

  useEffect(() => {
    if (isAdminRoute || legalDoc) return
    if (salon?.slug && !window.location.pathname.startsWith(`/s/${salon.slug}`)) {
      window.history.replaceState({}, '', `/s/${salon.slug}`)
    }
  }, [salon?.slug, isAdminRoute, legalDoc])

  useEffect(() => {
    if (isExpired) {
      setActivePage('subscription')
    }
  }, [isExpired])

  const openAdmin = () => {
    window.history.pushState({}, '', '/admin')
    setLegalDoc(null)
    setIsAdminRoute(true)
  }

  const exitAdmin = () => {
    window.history.pushState({}, '', salon?.slug ? `/s/${salon.slug}` : '/')
    setIsAdminRoute(false)
  }

  const openLegal = (docKey) => {
    const slug = docKey === 'terms' || docKey === 'refund-policy' ? docKey : 'privacy'
    window.history.pushState({}, '', `/${slug}`)
    setIsAdminRoute(false)
    setLegalDoc(slug)
    window.scrollTo(0, 0)
  }

  const closeLegal = () => {
    window.history.pushState({}, '', salon?.slug ? `/s/${salon.slug}` : '/')
    setLegalDoc(null)
    window.scrollTo(0, 0)
  }

  if (isAdminRoute) {
    return <AdminPage onExitAdmin={exitAdmin} />
  }

  if (legalDoc) {
    return <LegalPage activeDoc={legalDoc} onSelectDoc={openLegal} onBackHome={closeLegal} />
  }

  if (loading) {
    return (
      <div style={{ minHeight: '100vh', display: 'grid', placeItems: 'center', color: 'var(--ink-muted)' }}>
        Loading salon workspace...
      </div>
    )
  }

  if (!salon) {
    return <AuthPage onOpenAdmin={openAdmin} onOpenLegal={openLegal} />
  }

  const handleBillAppointment = (appt) => {
    setPendingBillAppt(appt)
    setActivePage('billing')
  }

  const renderPage = () => {
    if (activePage === 'subscription') {
      return <SubscriptionPage />
    }
    if (activePage === 'profile') {
      return <ProfilePage />
    }
    if (isExpired) {
      return <UpgradeGate expired onGoToBilling={() => setActivePage('subscription')} />
    }

    switch (activePage) {
      case 'dashboard':
        return <DashboardPage onNavigate={setActivePage} onBillAppointment={handleBillAppointment} />
      case 'booking':
        return <BookingPage onBillAppointment={handleBillAppointment} />
      case 'customers':
        return <CustomersPage />
      case 'services':
        return <ServicesPage />
      case 'billing':
        if (!hasModule('billing')) {
          return <UpgradeGate moduleName="Billing & Invoices" requiredPlan="standard" onGoToBilling={() => setActivePage('subscription')} />
        }
        return (
          <BillingPage
            pendingBillAppointment={pendingBillAppt}
            onClearPendingAppointment={() => setPendingBillAppt(null)}
          />
        )
      case 'staff':
        if (!hasModule('staff')) {
          return <UpgradeGate moduleName="Staff & Commissions" requiredPlan="premium" onGoToBilling={() => setActivePage('subscription')} />
        }
        return <StaffPage />
      case 'reports':
        if (!hasModule('reports')) {
          return <UpgradeGate moduleName="Daily & Monthly Reports" requiredPlan="standard" onGoToBilling={() => setActivePage('subscription')} />
        }
        return <ReportsPage />
      default:
        return <DashboardPage onNavigate={setActivePage} onBillAppointment={handleBillAppointment} />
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
