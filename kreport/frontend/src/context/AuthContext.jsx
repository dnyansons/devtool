import React, { createContext, useContext, useEffect, useState } from 'react'
import { apiRequest, getToken, setToken } from '../api/client'

const AuthContext = createContext(null)

export function AuthProvider({ children }) {
  const [user, setUser] = useState(null)
  const [center, setCenter] = useState(null)
  const [loading, setLoading] = useState(true)

  const loadMe = async () => {
    const token = getToken()
    if (!token) {
      setUser(null)
      setLoading(false)
      return
    }
    try {
      const res = await apiRequest('/api/auth/me')
      setUser(res.user)
      setCenter(res.center)
    } catch {
      setToken('')
      setUser(null)
      setCenter(null)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadMe()
  }, [])

  const applySession = (res) => {
    if (res.token) setToken(res.token)
    setUser(res.user)
    setCenter(res.center)
  }

  const logout = () => {
    setToken('')
    setUser(null)
  }

  return (
    <AuthContext.Provider value={{ user, center, setCenter, loading, applySession, logout, reload: loadMe }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  return useContext(AuthContext)
}
