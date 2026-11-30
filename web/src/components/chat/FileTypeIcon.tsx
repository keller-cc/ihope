import type { ComponentType } from 'react'
import {
  FileCodeFilledIcon,
  FileCsvFilledIcon,
  FileExcelFilledIcon,
  FileImageFilledIcon,
  FileJsonFilledIcon,
  FileMarkdownFilledIcon,
  FileMusicFilledIcon,
  FilePdfFilledIcon,
  FilePowerpointFilledIcon,
  FileTxtFilledIcon,
  FileUnknownFilledIcon,
  FileWordFilledIcon,
  FileZipFilledIcon,
  VideoFilledIcon,
} from 'tdesign-icons-react'

type IconComp = ComponentType<{ size?: string | number; className?: string }>

const BY_EXT: Record<string, IconComp> = {
  pdf: FilePdfFilledIcon,
  doc: FileWordFilledIcon,
  docx: FileWordFilledIcon,
  xls: FileExcelFilledIcon,
  xlsx: FileExcelFilledIcon,
  ppt: FilePowerpointFilledIcon,
  pptx: FilePowerpointFilledIcon,
  zip: FileZipFilledIcon,
  rar: FileZipFilledIcon,
  '7z': FileZipFilledIcon,
  gz: FileZipFilledIcon,
  csv: FileCsvFilledIcon,
  json: FileJsonFilledIcon,
  md: FileMarkdownFilledIcon,
  png: FileImageFilledIcon,
  jpg: FileImageFilledIcon,
  jpeg: FileImageFilledIcon,
  gif: FileImageFilledIcon,
  webp: FileImageFilledIcon,
  mp3: FileMusicFilledIcon,
  wav: FileMusicFilledIcon,
  m4a: FileMusicFilledIcon,
  mp4: VideoFilledIcon,
  mov: VideoFilledIcon,
  webm: VideoFilledIcon,
  txt: FileTxtFilledIcon,
  log: FileTxtFilledIcon,
  js: FileCodeFilledIcon,
  ts: FileCodeFilledIcon,
  tsx: FileCodeFilledIcon,
  py: FileCodeFilledIcon,
  go: FileCodeFilledIcon,
}

function resolveIcon(name: string, mime?: string): IconComp {
  const ext = name.includes('.') ? name.slice(name.lastIndexOf('.') + 1).toLowerCase() : ''
  if (ext && BY_EXT[ext]) return BY_EXT[ext]
  const m = (mime || '').toLowerCase()
  if (m === 'application/pdf') return FilePdfFilledIcon
  if (m.startsWith('image/')) return FileImageFilledIcon
  if (m.startsWith('audio/')) return FileMusicFilledIcon
  if (m.startsWith('video/')) return VideoFilledIcon
  if (m.includes('zip') || m.includes('compressed')) return FileZipFilledIcon
  if (m.startsWith('text/')) return FileTxtFilledIcon
  return FileUnknownFilledIcon
}

export function FileTypeIcon({
  name,
  mime,
  size = 32,
}: {
  name: string
  mime?: string
  size?: number
}) {
  const Icon = resolveIcon(name, mime)
  return <Icon size={size} className="im-msg__file-type-icon" />
}
