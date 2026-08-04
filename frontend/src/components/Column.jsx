import { useState } from 'react'
import TaskCard from './TaskCard'

export default function Column({
  column,
  prevStatus,
  nextStatus,
  tasks,
  onEdit,
  onDelete,
  onMove,
  onDrop,
}) {
  const [over, setOver] = useState(false)

  const handleDragOver = (e) => {
    e.preventDefault()
    setOver(true)
  }

  const handleDrop = (e) => {
    e.preventDefault()
    setOver(false)
    const id = e.dataTransfer.getData('text/plain')
    if (id) onDrop(id, column.id)
  }

  return (
    <section
      className={`column ${over ? 'column-over' : ''}`}
      onDragOver={handleDragOver}
      onDragLeave={() => setOver(false)}
      onDrop={handleDrop}
    >
      <header className="column-header">
        <h2>{column.title}</h2>
        <span className="column-count">{tasks.length}</span>
      </header>

      <div className="column-body">
        {tasks.length === 0 && <p className="column-empty">Nenhuma tarefa</p>}
        {tasks.map((task) => (
          <TaskCard
            key={task.id}
            task={task}
            canMoveLeft={Boolean(prevStatus)}
            canMoveRight={Boolean(nextStatus)}
            onEdit={() => onEdit(task)}
            onDelete={() => onDelete(task)}
            onMoveLeft={() => onMove(task, prevStatus)}
            onMoveRight={() => onMove(task, nextStatus)}
          />
        ))}
      </div>
    </section>
  )
}
