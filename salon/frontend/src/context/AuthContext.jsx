import React, { createContext, useContext, useEffect, useState, useCallback } from 'react'
import { apiRequest, getToken, setToken } from '../api/client'

const AuthContext = createContext(null)

export function AuthProvider({ children }) {
  const [token, setTok] = useState(() => getToken())
  const [salon, setSalon] = useState(null)
  const [user, setUser] = useState(null)
  const [subscription, setSubscription] = useState(null)
  const [loading, setLoading] = useState(Boolean(getToken()))

  const applySession = useCallback((data, nextToken) => {
    if (nextToken) {
      setToken(nextToken)
      setTok(nextToken)
    }
    setSalon(data.salon)
    setUser(data.user)
    setSubscription(data.subscription)
  }, [])

  const logout = useCallback(() => {
    setToken('')
    setTok('')
    setSalon(null)
    setUser(null)
    setSubscription(null)
  }, [])

  const refreshMe = useCallback(async () => {
    const activeToken = getToken()
    if (!activeToken) {
      setLoading(false)
      return
    }
    try {
      const data = await apiRequest('/api/auth/me')
      applySession(data)
    } catch (err) {
      if (err.status === 401) {
        logout()
      }
    } finally {
      setLoading(false)
    }
  }, [applySession, logout])

  useEffect(() => {
    refreshMe()
  }, [refreshMe])

  const login = async (payload) => {
    const data = await apiRequest('/api/auth/login', {
      method: 'POST',
      body: payload,
      auth: false,
    })
    applySession(data, data.token)
    return data
  }

  const register = async (payload) => {
    const data = await apiRequest('/api/auth/register', {
      method: 'POST',
      body: payload,
      auth: false,
    })
    applySession(data, data.token)
    return data
  }

  const updateSubscriptionState = (nextSalon, nextSub) => {
    if (nextSalon) setSalon(nextSalon)
    if (nextSub) setSubscription(nextSub)
  }

  const updateProfileState = (nextSalon, nextUser) => {
    if (nextSalon) setSalon(nextSalon)
    if (nextUser) setUser(nextUser)
  }

  const isExpired = Boolean(subscription && !subscription.is_accessible)

  const hasModule = (mod) => {
    if (!subscription || !subscription.is_accessible) return false
    return (subscription.enabled_modules || []).includes(mod)
  }

  return (
    <AuthContext.Provider
      value={{
        token,
        salon,
        user,
        subscription,
        loading,
        isExpired,
        hasModule,
        login,
        register,
        logout,
        refreshMe,
        updateSubscriptionState,
        updateProfileState,
      }}
    >
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  return useContext(AuthContext)
}
