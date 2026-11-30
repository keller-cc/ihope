import { type CSSProperties, useMemo } from 'react'
import {
  DndContext,
  type DragEndEvent,
  PointerSensor,
  closestCenter,
  useSensor,
  useSensors,
} from '@dnd-kit/core'
import {
  SortableContext,
  arrayMove,
  horizontalListSortingStrategy,
  useSortable,
} from '@dnd-kit/sortable'
import { CSS } from '@dnd-kit/utilities'
import type { PendingPasteImage } from '@/hooks/usePasteAttach'
import { formatFileSize } from '@/lib/chatFormat'
import { FileTypeIcon } from './FileTypeIcon'

export type { PendingPasteImage }

type Props = {
  images: PendingPasteImage[]
  file: File | null
  disabled?: boolean
  onReorder: (next: PendingPasteImage[]) => void
  onRemoveImage: (id: string) => void
  onRemoveFile: () => void
  onClear: () => void
  onOpenImage: (index: number) => void
}

function SortableThumb({
  item,
  disabled,
  onRemove,
  onOpen,
}: {
  item: PendingPasteImage
  disabled?: boolean
  onRemove: () => void
  onOpen: () => void
}) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({
    id: item.id,
    disabled,
  })
  const style: CSSProperties = {
    transform: CSS.Transform.toString(transform),
    transition,
    zIndex: isDragging ? 2 : undefined,
    opacity: isDragging ? 0.85 : 1,
  }

  return (
    <div
      ref={setNodeRef}
      style={style}
      className={isDragging ? 'im-paste-strip__thumb is-dragging' : 'im-paste-strip__thumb'}
      {...attributes}
      {...listeners}
    >
      <button
        type="button"
        className="im-paste-strip__preview"
        disabled={disabled}
        onClick={onOpen}
        aria-label="预览图片"
      >
        <img src={item.url} alt="" draggable={false} />
      </button>
      <button
        type="button"
        className="im-paste-strip__x"
        disabled={disabled}
        aria-label="移除"
        onPointerDown={(e) => e.stopPropagation()}
        onClick={(e) => {
          e.stopPropagation()
          onRemove()
        }}
      >
        ×
      </button>
    </div>
  )
}

export function PasteAttachStrip({
  images,
  file,
  disabled,
  onReorder,
  onRemoveImage,
  onRemoveFile,
  onClear,
  onOpenImage,
}: Props) {
  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 8 } }),
  )
  const ids = useMemo(() => images.map((x) => x.id), [images])

  if (!images.length && !file) return null

  const onDragEnd = (ev: DragEndEvent) => {
    const { active, over } = ev
    if (!over || active.id === over.id) return
    const oldIndex = images.findIndex((x) => x.id === active.id)
    const newIndex = images.findIndex((x) => x.id === over.id)
    if (oldIndex < 0 || newIndex < 0) return
    onReorder(arrayMove(images, oldIndex, newIndex))
  }

  return (
    <div className="im-paste-strip" aria-label="待发送附件">
      <div className="im-paste-strip__row">
        {images.length > 0 && (
          <DndContext sensors={sensors} collisionDetection={closestCenter} onDragEnd={onDragEnd}>
            <SortableContext items={ids} strategy={horizontalListSortingStrategy}>
              {images.map((item, i) => (
                <SortableThumb
                  key={item.id}
                  item={item}
                  disabled={disabled}
                  onRemove={() => onRemoveImage(item.id)}
                  onOpen={() => onOpenImage(i)}
                />
              ))}
            </SortableContext>
          </DndContext>
        )}
        {file && (
          <div className="im-paste-strip__file">
            <span className="im-paste-strip__file-icon" aria-hidden>
              <FileTypeIcon name={file.name} mime={file.type} size={28} />
            </span>
            <div className="im-paste-strip__file-meta">
              <span className="im-paste-strip__file-name" title={file.name}>
                {file.name}
              </span>
              <span className="im-paste-strip__file-size">{formatFileSize(file.size)}</span>
            </div>
            <button
              type="button"
              className="im-paste-strip__x"
              disabled={disabled}
              aria-label="移除文件"
              onClick={onRemoveFile}
            >
              ×
            </button>
          </div>
        )}
      </div>
      <button type="button" className="im-paste-strip__clear" disabled={disabled} onClick={onClear}>
        清空
      </button>
    </div>
  )
}
