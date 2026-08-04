export default function TaskCard({ task, canMoveLeft, canMoveRight, onEdit, onDelete, onMoveLeft, onMoveRight }) {
  return (
    <div
      className="task-card"
      draggable
      onDragStart={(e) => e.dataTransfer.setData('text/plain', task.id)}
    >
      <div className="task-card-top">
        <button className="task-card-btn" onClick={onEdit}>
          Editar
        </button>
        <button className="task-card-btn task-card-btn-danger" onClick={onDelete}>
          Excluir
        </button>
      </div>

      <h3 className="task-card-title">{task.title}</h3>
      {task.description && <p className="task-card-desc">{task.description}</p>}

      <div className="task-card-move">
        <button
          className="task-card-btn"
          onClick={onMoveLeft}
          disabled={!canMoveLeft}
          title="Mover para a coluna anterior"
        >
          &larr;
        </button>
        <button
          className="task-card-btn"
          onClick={onMoveRight}
          disabled={!canMoveRight}
          title="Mover para a próxima coluna"
        >
          &rarr;
        </button>
      </div>
    </div>
  )
}
