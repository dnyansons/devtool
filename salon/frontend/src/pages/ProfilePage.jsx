import React, { useEffect, useRef, useState } from 'react'
import { Upload, Trash2, Save, Building2, User, Sparkles, Copy, Check, Link as LinkIcon } from 'lucide-react'
import { apiRequest } from '../api/client'
import { useAuth } from '../context/AuthContext'

function resizeImageToDataURL(file, maxSize = 360) {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onerror = () => reject(new Error('Could not read image file'))
    reader.onload = () => {
      const img = new Image()
      img.onerror = () => reject(new Error('Unsupported or corrupted image file'))
      img.onload = () => {
        const scale = Math.min(1, maxSize / Math.max(img.width, img.height))
        const w = Math.max(1, Math.round(img.width * scale))
        const h = Math.max(1, Math.round(img.height * scale))
        const canvas = document.createElement('canvas')
        canvas.width = w
        canvas.height = h
        const ctx = canvas.getContext('2d')
        ctx.drawImage(img, 0, 0, w, h)
        const mime = file.type === 'image/jpeg' ? 'image/jpeg' : 'image/png'
        const out = mime === 'image/jpeg' ? canvas.toDataURL('image/jpeg', 0.88) : canvas.toDataURL('image/png')
        resolve(out)
      }
      img.src = reader.result
    }
    reader.readAsDataURL(file)
  })
}

export default function ProfilePage() {
  const { salon, user, updateProfileState } = useAuth()
  const fileRef = useRef(null)

  const [form, setForm] = useState({
    user_name: '',
    user_email: '',
    current_password: '',
    new_password: '',
    salon_name: '',
    owner_name: '',
    phone: '',
    email: '',
    address: '',
    city: '',
    state: '',
    pincode: '',
    tagline: '',
    gst_number: '',
    opening_hours: '',
    website: '',
    instagram: '',
    about: '',
    upi_id: '',
  })
  const [logoURLInput, setLogoURLInput] = useState('')
  const [logoBusy, setLogoBusy] = useState(false)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')
  const [copied, setCopied] = useState(false)

  const hydrate = (s, u) => {
    if (!s) return
    setForm((prev) => ({
      ...prev,
      user_name: u?.name || s.owner_name || '',
      user_email: u?.email || s.email || '',
      current_password: '',
      new_password: '',
      salon_name: s.name || '',
      owner_name: s.owner_name || '',
      phone: s.phone || '',
      email: s.email || '',
      address: s.address || '',
      city: s.city || '',
      state: s.state || '',
      pincode: s.pincode || '',
      tagline: s.tagline || '',
      gst_number: s.gst_number || '',
      opening_hours: s.opening_hours || '',
      website: s.website || '',
      instagram: s.instagram || '',
      about: s.about || '',
      upi_id: s.upi_id || '',
    }))
    if (s.logo_url && !s.logo_url.startsWith('data:')) {
      setLogoURLInput(s.logo_url)
    } else {
      setLogoURLInput('')
    }
  }

  useEffect(() => {
    hydrate(salon, user)
    apiRequest('/api/profile')
      .then((res) => {
        if (res.salon) {
          updateProfileState(res.salon, res.user)
          hydrate(res.salon, res.user)
        }
      })
      .catch(() => {})
  }, [])

  const handleFileChange = async (e) => {
    const file = e.target.files && e.target.files[0]
    e.target.value = ''
    if (!file) return
    setError('')
    setSuccess('')
    setLogoBusy(true)
    try {
      const dataUrl = await resizeImageToDataURL(file, 360)
      const res = await apiRequest('/api/profile/logo', {
        method: 'POST',
        body: { logo_url: dataUrl },
      })
      updateProfileState(res.salon, null)
      setLogoURLInput('')
      setSuccess('Salon logo updated and synced across your dashboard, receipts, and login portal.')
    } catch (err) {
      setError(err.message)
    } finally {
      setLogoBusy(false)
    }
  }

  const applyLogoURL = async () => {
    if (!logoURLInput.trim()) return
    setError('')
    setSuccess('')
    setLogoBusy(true)
    try {
      const res = await apiRequest('/api/profile/logo', {
        method: 'POST',
        body: { logo_url: logoURLInput.trim() },
      })
      updateProfileState(res.salon, null)
      setSuccess('Salon logo URL saved.')
    } catch (err) {
      setError(err.message)
    } finally {
      setLogoBusy(false)
    }
  }

  const removeLogo = async () => {
    setError('')
    setSuccess('')
    setLogoBusy(true)
    try {
      const res = await apiRequest('/api/profile/logo', { method: 'DELETE' })
      updateProfileState(res.salon, null)
      setLogoURLInput('')
      setSuccess('Salon logo removed.')
    } catch (err) {
      setError(err.message)
    } finally {
      setLogoBusy(false)
    }
  }

  const saveProfile = async (e) => {
    e.preventDefault()
    setError('')
    setSuccess('')
    setSaving(true)
    try {
      const res = await apiRequest('/api/profile', {
        method: 'PUT',
        body: {
          ...form,
          owner_name: form.user_name,
        },
      })
      updateProfileState(res.salon, res.user)
      setForm((prev) => ({ ...prev, current_password: '', new_password: '' }))
      setSuccess('Profile, salon details, and additional information saved.')
    } catch (err) {
      setError(err.message)
    } finally {
      setSaving(false)
    }
  }

  const portalUrl = `${window.location.origin}/s/${salon?.slug}/login`
  const copyUrl = () => {
    if (navigator.clipboard) navigator.clipboard.writeText(portalUrl).catch(() => {})
    setCopied(true)
    setTimeout(() => setCopied(false), 1800)
  }

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Salon Profile &amp; Branding</h1>
          <p className="page-sub">Update your owner login profile, salon logo, address, GSTIN, hours, and additional details.</p>
        </div>
      </div>

      {error && <div className="alert-error">{error}</div>}
      {success && <div className="alert-success">{success}</div>}

      <div className="grid-2" style={{ alignItems: 'start' }}>
        <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>
          <div className="card">
            <h3 style={{ margin: '0 0 12px', fontSize: 17, display: 'flex', alignItems: 'center', gap: 8 }}>
              <Sparkles size={17} color="var(--accent)" /> Salon Logo
            </h3>
            <p style={{ margin: '0 0 16px', fontSize: 13.5, color: 'var(--ink-muted)' }}>
              Your logo appears on your sidebar, dedicated salon login portal, and printable customer receipts.
            </p>

            <div style={{ display: 'flex', alignItems: 'center', gap: 18, flexWrap: 'wrap', marginBottom: 16 }}>
              <div
                style={{
                  width: 96,
                  height: 96,
                  borderRadius: 16,
                  border: '1px solid var(--border)',
                  background: 'var(--surface-alt)',
                  display: 'grid',
                  placeItems: 'center',
                  overflow: 'hidden',
                  flexShrink: 0,
                }}
              >
                {salon?.logo_url ? (
                  <img
                    src={salon.logo_url}
                    alt={`${salon.name} logo`}
                    style={{ width: '100%', height: '100%', objectFit: 'cover' }}
                  />
                ) : (
                  <span className="font-serif" style={{ fontSize: 38, color: 'var(--accent)' }}>
                    {(salon?.name || 'S').slice(0, 1).toUpperCase()}
                  </span>
                )}
              </div>

              <div style={{ display: 'flex', flexDirection: 'column', gap: 8, flex: 1, minWidth: 180 }}>
                <input
                  ref={fileRef}
                  type="file"
                  accept="image/png,image/jpeg,image/webp,image/gif"
                  onChange={handleFileChange}
                  style={{ display: 'none' }}
                />
                <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
                  <button
                    type="button"
                    className="btn btn-primary btn-sm"
                    disabled={logoBusy}
                    onClick={() => fileRef.current && fileRef.current.click()}
                  >
                    <Upload size={14} /> {logoBusy ? 'Uploading...' : salon?.logo_url ? 'Change Logo' : 'Upload Logo'}
                  </button>
                  {salon?.logo_url && (
                    <button
                      type="button"
                      className="btn btn-ghost btn-sm"
                      style={{ color: 'var(--danger)' }}
                      disabled={logoBusy}
                      onClick={removeLogo}
                    >
                      <Trash2 size={14} /> Remove
                    </button>
                  )}
                </div>
                <span style={{ fontSize: 12, color: 'var(--ink-muted)' }}>
                  PNG, JPG, WebP, or GIF (auto-resized to crisp 360px square).
                </span>
              </div>
            </div>

            <div className="field" style={{ marginBottom: 0 }}>
              <label>Or use an external logo image URL</label>
              <div style={{ display: 'flex', gap: 8 }}>
                <input
                  type="url"
                  className="input"
                  placeholder="https://example.com/logo.png"
                  value={logoURLInput}
                  onChange={(e) => setLogoURLInput(e.target.value)}
                />
                <button type="button" className="btn btn-secondary btn-sm" disabled={logoBusy || !logoURLInput.trim()} onClick={applyLogoURL}>
                  <LinkIcon size={14} /> Apply
                </button>
              </div>
            </div>
          </div>

          <div className="card">
            <h3 style={{ margin: '0 0 8px', fontSize: 17 }}>Dedicated Salon Login Portal</h3>
            <p style={{ margin: '0 0 12px', fontSize: 13.5, color: 'var(--ink-muted)' }}>
              Share this URL with your front desk or bookmark it to open your branded login page directly.
            </p>
            <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
              <code style={{ flex: 1, padding: '8px 10px', background: 'var(--surface-alt)', borderRadius: 8, fontSize: 12.5, wordBreak: 'break-all' }}>
                {portalUrl}
              </code>
              <button type="button" className="btn btn-secondary btn-sm" onClick={copyUrl}>
                {copied ? <Check size={14} /> : <Copy size={14} />}
                {copied ? 'Copied' : 'Copy URL'}
              </button>
            </div>
          </div>
        </div>

        <form className="card" onSubmit={saveProfile}>
          <h3 style={{ margin: '0 0 14px', fontSize: 17, display: 'flex', alignItems: 'center', gap: 8 }}>
            <User size={17} color="var(--accent)" /> Owner Profile &amp; Login Credentials
          </h3>

          <div className="grid-2" style={{ gap: 12 }}>
            <div className="field">
              <label>Your Name (Owner) *</label>
              <input
                className="input"
                value={form.user_name}
                onChange={(e) => setForm({ ...form, user_name: e.target.value })}
                required
              />
            </div>
            <div className="field">
              <label>Login Email *</label>
              <input
                type="email"
                className="input"
                value={form.user_email}
                onChange={(e) => setForm({ ...form, user_email: e.target.value })}
                required
              />
            </div>
          </div>

          <div className="grid-2" style={{ gap: 12 }}>
            <div className="field">
              <label>Current Password (to change)</label>
              <input
                type="password"
                className="input"
                placeholder="Leave blank to keep current"
                value={form.current_password}
                onChange={(e) => setForm({ ...form, current_password: e.target.value })}
              />
            </div>
            <div className="field">
              <label>New Password (min 6 chars)</label>
              <input
                type="password"
                minLength={form.new_password ? 6 : undefined}
                className="input"
                placeholder="Optional new password"
                value={form.new_password}
                onChange={(e) => setForm({ ...form, new_password: e.target.value })}
              />
            </div>
          </div>

          <div style={{ height: 1, background: 'var(--border)', margin: '8px 0 18px' }} />

          <h3 style={{ margin: '0 0 14px', fontSize: 17, display: 'flex', alignItems: 'center', gap: 8 }}>
            <Building2 size={17} color="var(--accent)" /> Salon Business &amp; Additional Information
          </h3>

          <div className="grid-2" style={{ gap: 12 }}>
            <div className="field">
              <label>Salon Name *</label>
              <input
                className="input"
                value={form.salon_name}
                onChange={(e) => setForm({ ...form, salon_name: e.target.value })}
                required
              />
            </div>
            <div className="field">
              <label>Tagline</label>
              <input
                className="input"
                placeholder="e.g. Hair, Skin & Grooming Studio"
                value={form.tagline}
                onChange={(e) => setForm({ ...form, tagline: e.target.value })}
              />
            </div>
          </div>

          <div className="grid-2" style={{ gap: 12 }}>
            <div className="field">
              <label>Contact Phone *</label>
              <input
                className="input"
                value={form.phone}
                onChange={(e) => setForm({ ...form, phone: e.target.value })}
                required
              />
            </div>
            <div className="field">
              <label>Business Email *</label>
              <input
                type="email"
                className="input"
                value={form.email}
                onChange={(e) => setForm({ ...form, email: e.target.value })}
                required
              />
            </div>
          </div>

          <div className="field">
            <label>Street Address</label>
            <input
              className="input"
              placeholder="Shop no, street, landmark..."
              value={form.address}
              onChange={(e) => setForm({ ...form, address: e.target.value })}
            />
          </div>

          <div className="grid-3" style={{ gap: 12 }}>
            <div className="field">
              <label>City</label>
              <input className="input" value={form.city} onChange={(e) => setForm({ ...form, city: e.target.value })} />
            </div>
            <div className="field">
              <label>State</label>
              <input className="input" placeholder="Maharashtra" value={form.state} onChange={(e) => setForm({ ...form, state: e.target.value })} />
            </div>
            <div className="field">
              <label>Pincode</label>
              <input className="input" placeholder="400050" value={form.pincode} onChange={(e) => setForm({ ...form, pincode: e.target.value })} />
            </div>
          </div>

          <div className="grid-2" style={{ gap: 12 }}>
            <div className="field">
              <label>Opening Hours</label>
              <input
                className="input"
                placeholder="Tue–Sun • 10:00 AM – 8:30 PM"
                value={form.opening_hours}
                onChange={(e) => setForm({ ...form, opening_hours: e.target.value })}
              />
            </div>
            <div className="field">
              <label>GSTIN / Tax Registration</label>
              <input
                className="input"
                placeholder="27AABCU9603R1ZM"
                value={form.gst_number}
                onChange={(e) => setForm({ ...form, gst_number: e.target.value.toUpperCase() })}
              />
            </div>
          </div>

          <div className="grid-2" style={{ gap: 12 }}>
            <div className="field">
              <label>Website</label>
              <input
                className="input"
                placeholder="https://yoursalon.in"
                value={form.website}
                onChange={(e) => setForm({ ...form, website: e.target.value })}
              />
            </div>
            <div className="field">
              <label>Instagram Handle</label>
              <input
                className="input"
                placeholder="@yoursalon"
                value={form.instagram}
                onChange={(e) => setForm({ ...form, instagram: e.target.value })}
              />
            </div>
          </div>

          <div className="field">
            <label>Salon Merchant UPI ID (for Customer Payment QR Scanner)</label>
            <input
              className="input"
              placeholder="e.g. yoursalon@okaxis or 9820144120@ybl"
              value={form.upi_id}
              onChange={(e) => setForm({ ...form, upi_id: e.target.value.toLowerCase().trim() })}
            />
          </div>

          <div className="field">
            <label>About Salon / Receipt Footer Note</label>
            <textarea
              className="textarea"
              rows={3}
              placeholder="Specialties, hygiene promise, or note printed on invoices..."
              value={form.about}
              onChange={(e) => setForm({ ...form, about: e.target.value })}
            />
          </div>

          <div style={{ display: 'flex', justifyContent: 'flex-end' }}>
            <button type="submit" className="btn btn-primary" disabled={saving}>
              <Save size={15} /> {saving ? 'Saving Changes...' : 'Save Profile & Details'}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
