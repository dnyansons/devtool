import React, { useEffect, useMemo, useState } from 'react'
import { Plus, Pencil, Trash2, Clock, FolderPlus, Check, X } from 'lucide-react'
import { apiRequest, formatINR } from '../api/client'
import Modal from '../components/Modal'

export default function ServicesPage() {
  const [services, setServices] = useState([])
  const [categories, setCategories] = useState([])
  const [catFilter, setCatFilter] = useState('All')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const [showModal, setShowModal] = useState(false)
  const [editing, setEditing] = useState(null)
  const [customCatMode, setCustomCatMode] = useState(false)
  const [customCatName, setCustomCatName] = useState('')
  const [form, setForm] = useState({
    name: '',
    category: 'Haircut',
    duration_min: 45,
    price_inr: 500,
    description: '',
    is_active: true,
  })
  const [saving, setSaving] = useState(false)

  const [showCatModal, setShowCatModal] = useState(false)
  const [newCatInput, setNewCatInput] = useState('')
  const [catError, setCatError] = useState('')
  const [catBusy, setCatBusy] = useState(false)
  const [renamingId, setRenamingId] = useState(null)
  const [renameVal, setRenameVal] = useState('')

  const load = async () => {
    setLoading(true)
    setError('')
    try {
      const res = await apiRequest('/api/services')
      setServices(res.services || [])
      setCategories(res.categories || [])
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load()
  }, [])

  const categoryNames = useMemo(() => {
    const names = categories.map((c) => c.name)
    for (const s of services) {
      if (s.category && !names.some((n) => n.toLowerCase() === s.category.toLowerCase())) {
        names.push(s.category)
      }
    }
    return names
  }, [categories, services])

  const filterTabs = useMemo(() => ['All', ...categoryNames], [categoryNames])

  useEffect(() => {
    if (catFilter !== 'All' && !categoryNames.includes(catFilter)) {
      setCatFilter('All')
    }
  }, [catFilter, categoryNames])

  const openAdd = () => {
    setEditing(null)
    setCustomCatMode(false)
    setCustomCatName('')
    const defaultCat = catFilter !== 'All' ? catFilter : categoryNames[0] || 'Haircut'
    setForm({ name: '', category: defaultCat, duration_min: 45, price_inr: 500, description: '', is_active: true })
    setShowModal(true)
  }

  const openEdit = (s) => {
    setEditing(s)
    setCustomCatMode(false)
    setCustomCatName('')
    setForm({
      name: s.name,
      category: s.category,
      duration_min: s.duration_min,
      price_inr: s.price_inr,
      description: s.description || '',
      is_active: s.is_active,
    })
    setShowModal(true)
  }

  const save = async (e) => {
    e.preventDefault()
    setSaving(true)
    setError('')
    try {
      const chosenCategory = customCatMode ? customCatName.trim() : form.category
      if (!chosenCategory || chosenCategory.length < 2) {
        throw new Error('Category name must be at least 2 characters')
      }
      const payload = {
        ...form,
        category: chosenCategory,
        duration_min: Number(form.duration_min),
        price_inr: Number(form.price_inr),
      }
      if (editing) {
        await apiRequest(`/api/services/${editing.id}`, { method: 'PUT', body: payload })
      } else {
        await apiRequest('/api/services', { method: 'POST', body: payload })
      }
      setShowModal(false)
      load()
    } catch (err) {
      setError(err.message)
    } finally {
      setSaving(false)
    }
  }

  const remove = async (id) => {
    try {
      await apiRequest(`/api/services/${id}`, { method: 'DELETE' })
      load()
    } catch (err) {
      setError(err.message)
    }
  }

  const createCategory = async (e) => {
    e.preventDefault()
    const clean = newCatInput.trim()
    if (!clean) return
    setCatBusy(true)
    setCatError('')
    try {
      await apiRequest('/api/service-categories', {
        method: 'POST',
        body: { name: clean },
      })
      setNewCatInput('')
      await load()
    } catch (err) {
      setCatError(err.message)
    } finally {
      setCatBusy(false)
    }
  }

  const saveRename = async (id) => {
    const clean = renameVal.trim()
    if (!clean) return
    setCatBusy(true)
    setCatError('')
    try {
      await apiRequest(`/api/service-categories/${id}`, {
        method: 'PUT',
        body: { name: clean },
      })
      setRenamingId(null)
      await load()
    } catch (err) {
      setCatError(err.message)
    } finally {
      setCatBusy(false)
    }
  }

  const deleteCategory = async (id) => {
    setCatBusy(true)
    setCatError('')
    try {
      await apiRequest(`/api/service-categories/${id}`, { method: 'DELETE' })
      await load()
    } catch (err) {
      setCatError(err.message)
    } finally {
      setCatBusy(false)
    }
  }

  const visible = services.filter((s) => catFilter === 'All' || s.category.toLowerCase() === catFilter.toLowerCase())

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Service Menu</h1>
          <p className="page-sub">Organize Haircut, Facial, Grooming, or custom categories with durations and INR pricing.</p>
        </div>
        <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
          <button
            type="button"
            className="btn btn-secondary"
            onClick={() => {
              setCatError('')
              setNewCatInput('')
              setRenamingId(null)
              setShowCatModal(true)
            }}
          >
            <FolderPlus size={16} /> Categories ({categoryNames.length})
          </button>
          <button type="button" className="btn btn-primary" onClick={openAdd}>
            <Plus size={16} /> Add Service
          </button>
        </div>
      </div>

      {error && <div className="alert-error">{error}</div>}

      <div style={{ marginBottom: 18 }}>
        <div className="tabs">
          {filterTabs.map((c) => (
            <button key={c} type="button" className={`tab-btn ${catFilter === c ? 'active' : ''}`} onClick={() => setCatFilter(c)}>
              {c}
            </button>
          ))}
        </div>
      </div>

      {loading ? (
        <div className="card">Loading services...</div>
      ) : visible.length === 0 ? (
        <div className="card" style={{ textAlign: 'center', color: 'var(--ink-muted)', padding: 36 }}>
          No services in this category yet.{' '}
          <button type="button" className="btn btn-primary btn-sm" style={{ marginLeft: 8 }} onClick={openAdd}>
            <Plus size={14} /> Add Service
          </button>
        </div>
      ) : (
        <div className="grid-3">
          {visible.map((s) => (
            <div key={s.id} className="card card-hover" style={{ display: 'flex', flexDirection: 'column', justifyContent: 'space-between', opacity: s.is_active ? 1 : 0.65 }}>
              <div>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 8 }}>
                  <span className="badge badge-rose">{s.category}</span>
                  <span className={`badge ${s.is_active ? 'badge-sage' : 'badge-neutral'}`}>
                    {s.is_active ? 'Active' : 'Inactive'}
                  </span>
                </div>
                <h3 style={{ margin: '0 0 6px', fontSize: 17 }}>{s.name}</h3>
                <p style={{ margin: 0, fontSize: 13, color: 'var(--ink-muted)', minHeight: 36 }}>
                  {s.description || 'Salon treatment service'}
                </p>
              </div>

              <div style={{ marginTop: 16, paddingTop: 12, borderTop: '1px solid var(--border)', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <div>
                  <div className="tabular" style={{ fontSize: 20, fontWeight: 700 }}>{formatINR(s.price_inr)}</div>
                  <div style={{ fontSize: 12, color: 'var(--ink-muted)', display: 'flex', alignItems: 'center', gap: 4 }}>
                    <Clock size={12} /> {s.duration_min} mins
                  </div>
                </div>
                <div style={{ display: 'flex', gap: 6 }}>
                  <button type="button" className="btn btn-secondary btn-sm" onClick={() => openEdit(s)}>
                    <Pencil size={13} /> Edit
                  </button>
                  <button type="button" className="btn btn-ghost btn-sm" style={{ color: 'var(--danger)' }} onClick={() => remove(s.id)}>
                    <Trash2 size={14} />
                  </button>
                </div>
              </div>
            </div>
          ))}
        </div>
      )}

      {showModal && (
        <Modal title={editing ? 'Edit Service' : 'Add Service'} onClose={() => setShowModal(false)}>
          <form onSubmit={save}>
            <div className="field">
              <label>Service Name *</label>
              <input className="input" placeholder="e.g. Signature Haircut" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} required />
            </div>

            <div className="field">
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <label style={{ margin: 0 }}>Category *</label>
                <button
                  type="button"
                  className="btn btn-ghost btn-sm"
                  style={{ padding: '2px 8px', minHeight: 'auto', color: 'var(--accent)' }}
                  onClick={() => setCustomCatMode((v) => !v)}
                >
                  {customCatMode ? 'Choose Existing' : '+ New Category'}
                </button>
              </div>
              {customCatMode ? (
                <input
                  className="input"
                  placeholder="Enter new category (e.g. Spa & Massage, Hair Color)"
                  value={customCatName}
                  onChange={(e) => setCustomCatName(e.target.value)}
                  required
                />
              ) : (
                <select className="select" value={form.category} onChange={(e) => setForm({ ...form, category: e.target.value })}>
                  {categoryNames.map((name) => (
                    <option key={name} value={name}>{name}</option>
                  ))}
                </select>
              )}
            </div>

            <div className="grid-2" style={{ gap: 12 }}>
              <div className="field">
                <label>Duration (min) *</label>
                <input type="number" min={5} step={5} className="input" value={form.duration_min} onChange={(e) => setForm({ ...form, duration_min: e.target.value })} required />
              </div>
              <div className="field">
                <label>Price (₹) *</label>
                <input type="number" min={0} step={10} className="input" value={form.price_inr} onChange={(e) => setForm({ ...form, price_inr: e.target.value })} required />
              </div>
            </div>

            <div className="field">
              <label>Description</label>
              <textarea className="textarea" rows={2} value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />
            </div>
            <label style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 18, fontSize: 13.5 }}>
              <input type="checkbox" checked={form.is_active} onChange={(e) => setForm({ ...form, is_active: e.target.checked })} />
              Service active for new appointments
            </label>
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10 }}>
              <button type="button" className="btn btn-secondary" onClick={() => setShowModal(false)}>Cancel</button>
              <button type="submit" className="btn btn-primary" disabled={saving}>
                {saving ? 'Saving...' : 'Save Service'}
              </button>
            </div>
          </form>
        </Modal>
      )}

      {showCatModal && (
        <Modal
          title="Service Menu Categories"
          subtitle="Create custom categories, rename existing ones, or remove unused categories."
          onClose={() => setShowCatModal(false)}
        >
          {catError && <div className="alert-error">{catError}</div>}

          <form onSubmit={createCategory} style={{ display: 'flex', gap: 8, marginBottom: 16 }}>
            <input
              className="input"
              placeholder="e.g. Hair Color, Bridal, Spa & Massage"
              value={newCatInput}
              onChange={(e) => setNewCatInput(e.target.value)}
              minLength={2}
              maxLength={40}
              required
            />
            <button type="submit" className="btn btn-primary" disabled={catBusy}>
              <Plus size={15} /> Add
            </button>
          </form>

          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            {categories.map((cat) => (
              <div
                key={cat.id}
                style={{
                  border: '1px solid var(--border)',
                  borderRadius: 10,
                  padding: '10px 12px',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  gap: 8,
                  background: 'var(--surface-warm)',
                }}
              >
                {renamingId === cat.id ? (
                  <div style={{ display: 'flex', gap: 6, flex: 1 }}>
                    <input
                      className="input"
                      value={renameVal}
                      onChange={(e) => setRenameVal(e.target.value)}
                      autoFocus
                    />
                    <button type="button" className="btn btn-primary btn-sm" disabled={catBusy} onClick={() => saveRename(cat.id)}>
                      <Check size={14} />
                    </button>
                    <button type="button" className="btn btn-ghost btn-sm" onClick={() => setRenamingId(null)}>
                      <X size={14} />
                    </button>
                  </div>
                ) : (
                  <>
                    <div>
                      <strong style={{ fontSize: 14 }}>{cat.name}</strong>
                      <span style={{ fontSize: 12, color: 'var(--ink-muted)', marginLeft: 8 }}>
                        {cat.service_count} service{cat.service_count === 1 ? '' : 's'}
                      </span>
                    </div>
                    <div style={{ display: 'flex', gap: 4 }}>
                      <button
                        type="button"
                        className="btn btn-secondary btn-sm"
                        onClick={() => {
                          setRenamingId(cat.id)
                          setRenameVal(cat.name)
                          setCatError('')
                        }}
                      >
                        <Pencil size={13} />
                      </button>
                      <button
                        type="button"
                        className="btn btn-ghost btn-sm"
                        style={{ color: 'var(--danger)' }}
                        disabled={catBusy || cat.service_count > 0}
                        title={cat.service_count > 0 ? 'Move or delete services in this category first' : 'Delete empty category'}
                        onClick={() => deleteCategory(cat.id)}
                      >
                        <Trash2 size={14} />
                      </button>
                    </div>
                  </>
                )}
              </div>
            ))}
          </div>
        </Modal>
      )}
    </div>
  )
}
