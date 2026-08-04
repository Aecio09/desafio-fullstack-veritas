import { useState } from 'react'

const STATUS_OPTIONS = [
  { id: 'a_fazer', label: 'A Fazer' },
  { id: 'em_progresso', label: 'Em Progresso' },
  { id: 'concluida', label: 'Concluídas' },
]

export default function TaskModal({ task, onSave, onClose }) {
  const [title, setTitle] = useState(task?.title || '')
  const [description, setDescription] = useState(task?.description || '')
  const [status, setStatus] = useState(task?.status || 'a_fazer')
  const [saving, setSaving] = useState(false)

  const handleSubmit = async (e) => {
    e.preventDefault()
    if (!title.trim() || saving) return

    setSaving(true)
    const ok = await onSave({
      title: title.trim(),
      description: description.trim(),
      status,
    })
    if (!ok) setSaving(false)
  }

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <form className="modal" onSubmit={handleSubmit} onClick={(e) => e.stopPropagation()}>
        <h2>{task ? 'Editar tarefa' : 'Nova tarefa'}</h2>

        <label className="modal-field">
          Título
          <input
            type="text"
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            placeholder="Ex.: Estudar Go"
            autoFocus
            required
          />
        </label>

        <label className="modal-field">
          Descrição (opcional)
          <textarea
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            placeholder="Detalhes da tarefa"
            rows={3}
          />
        </label>

        <label className="modal-field">
          Coluna
          <select value={status} onChange={(e) => setStatus(e.target.value)}>
            {STATUS_OPTIONS.map((opt) => (
              <option key={opt.id} value={opt.id}>
                {opt.label}
              </option>
            ))}
          </select>
        </label>

        <div className="modal-actions">
          <button type="button" className="btn" onClick={onClose} disabled={saving}>
            Cancelar
          </button>
          <button type="submit" className="btn btn-primary" disabled={saving}>
            {saving ? 'Salvando...' : 'Salvar'}
          </button>
        </div>
      </form>
    </div>
  )
}
