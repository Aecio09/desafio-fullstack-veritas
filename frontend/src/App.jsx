import { useEffect, useState } from 'react'
import { getTasks, createTask, updateTask, deleteTask } from './api'
import Column from './components/Column'
import TaskModal from './components/TaskModal'

const COLUMNS = [
  { id: 'a_fazer', title: 'A Fazer' },
  { id: 'em_progresso', title: 'Em Progresso' },
  { id: 'concluida', title: 'Concluídas' },
]

export default function App() {
  const [tasks, setTasks] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [modalOpen, setModalOpen] = useState(false)
  const [editingTask, setEditingTask] = useState(null)

  const loadTasks = async () => {
    try {
      const data = await getTasks()
      setTasks(data)
      setError('')
    } catch (err) {
      setError('Não foi possível carregar as tarefas. Verifique se o servidor está rodando.')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadTasks()
  }, [])

  const openCreate = () => {
    setEditingTask(null)
    setModalOpen(true)
  }

  const openEdit = (task) => {
    setEditingTask(task)
    setModalOpen(true)
  }

  const handleSave = async (task) => {
    try {
      if (editingTask) {
        const updated = await updateTask({ ...task, id: editingTask.id })
        setTasks(tasks.map((t) => (t.id === updated.id ? updated : t)))
      } else {
        const created = await createTask(task)
        setTasks([...tasks, created])
      }
      setError('')
      setModalOpen(false)
      return true
    } catch (err) {
      setError('Erro ao salvar a tarefa. Tente novamente.')
      return false
    }
  }

  // move com atualização otimista para a UI ficar responsiva
  const handleMove = async (task, status) => {
    const previous = tasks
    setTasks(tasks.map((t) => (t.id === task.id ? { ...t, status } : t)))
    try {
      const updated = await updateTask({ ...task, status })
      setTasks((current) => current.map((t) => (t.id === updated.id ? updated : t)))
    } catch (err) {
      setTasks(previous)
      setError('Erro ao mover a tarefa. Tente novamente.')
    }
  }

  const handleDelete = async (task) => {
    try {
      await deleteTask(task.id)
      setTasks(tasks.filter((t) => t.id !== task.id))
    } catch (err) {
      setError('Erro ao excluir a tarefa. Tente novamente.')
    }
  }

  const handleDrop = (taskId, status) => {
    const task = tasks.find((t) => t.id === taskId)
    if (task && task.status !== status) {
      handleMove(task, status)
    }
  }

  return (
    <div className="app">
      <header className="app-header">
        <h1>Kanban</h1>
        <button className="btn btn-primary" onClick={openCreate}>
          Nova tarefa
        </button>
      </header>

      {error && <div className="alert alert-error">{error}</div>}
      {loading && <p className="loading">Carregando tarefas...</p>}

      {!loading && (
        <main className="board">
          {COLUMNS.map((column, index) => (
            <Column
              key={column.id}
              column={column}
              prevStatus={index > 0 ? COLUMNS[index - 1].id : null}
              nextStatus={index < COLUMNS.length - 1 ? COLUMNS[index + 1].id : null}
              tasks={tasks.filter((t) => t.status === column.id)}
              onEdit={openEdit}
              onDelete={handleDelete}
              onMove={handleMove}
              onDrop={handleDrop}
            />
          ))}
        </main>
      )}

      {modalOpen && (
        <TaskModal
          task={editingTask}
          onSave={handleSave}
          onClose={() => setModalOpen(false)}
        />
      )}
    </div>
  )
}
