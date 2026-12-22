import {
  IconAlertCircle,
  IconAlertTriangle,
  IconArrowDown,
  IconArrowLeft,
  IconArrowUp,
  IconArrowsSort,
  IconChevronDown,
  IconChevronLeft,
  IconChevronRight,
  IconCircleCheck,
  IconDots,
  IconEye,
  IconEyeOff,
  IconInfoCircle,
  IconPencil,
  IconSearch,
  IconX,
  type Icon,
} from '@tabler/icons-react'
import { icon } from '../tokens/tokens.ts'

// The kit's own icons are Tabler at the app's stroke, so they match the icons areas pass in.
function kitIcon(Tabler: Icon) {
  return function KitIcon({ size = icon.text.size, className }: { size?: number; className?: string }) {
    return <Tabler size={size} stroke={icon.text.stroke} className={className} aria-hidden="true" />
  }
}

export const CloseIcon = kitIcon(IconX)
export const ArrowUpIcon = kitIcon(IconArrowUp)
export const ArrowDownIcon = kitIcon(IconArrowDown)
export const ArrowsSortIcon = kitIcon(IconArrowsSort)
export const ArrowLeftIcon = kitIcon(IconArrowLeft)
export const SearchIcon = kitIcon(IconSearch)
export const ChevronLeftIcon = kitIcon(IconChevronLeft)
export const ChevronDownIcon = kitIcon(IconChevronDown)
export const ChevronRightIcon = kitIcon(IconChevronRight)
export const DotsIcon = kitIcon(IconDots)
export const EyeIcon = kitIcon(IconEye)
export const EyeOffIcon = kitIcon(IconEyeOff)
export const PencilIcon = kitIcon(IconPencil)
export const AlertCircleIcon = kitIcon(IconAlertCircle)
export const AlertTriangleIcon = kitIcon(IconAlertTriangle)
export const CircleCheckIcon = kitIcon(IconCircleCheck)
export const InfoCircleIcon = kitIcon(IconInfoCircle)
