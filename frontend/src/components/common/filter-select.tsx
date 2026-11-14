import { Label } from "@/components/ui/label"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import type { FilterItem } from "@/api/types"
import { FILTER_ALL } from "./filter-constants"

interface FilterSelectProps {
  label: string
  items?: FilterItem[]
  selected: string | null
  /** 传 null 表示清空筛选。 */
  onChange: (value: string | null) => void
  /** 选项列表里显示的数量含义，默认"项"。 */
  unit?: string
}

/**
 * 侧栏筛选下拉框。课程页和教师页共用。
 *
 * 选项右侧带数量——这是筛选器最有用的信息：读者在点之前就知道
 * 这个条件会不会把结果筛空。
 */
export function FilterSelect({
  label,
  items,
  selected,
  onChange,
  unit = "门",
}: FilterSelectProps) {
  if (!items) return null

  const selectedItem = selected
    ? items.find((item) => item.name === selected)
    : undefined

  return (
    <div className="space-y-2">
      <Label className="text-meta text-muted-foreground">{label}</Label>
      <Select
        value={selected ?? FILTER_ALL}
        onValueChange={(value) => onChange(value === FILTER_ALL ? null : value)}
      >
        <SelectTrigger className="w-full [&>[data-slot=select-value]]:min-w-0 [&>[data-slot=select-value]]:flex-1 [&>[data-slot=select-value]]:gap-0 [&>[data-slot=select-value]>span]:w-full">
          <SelectValue>
            {selectedItem ? (
              <FilterOptionLabel item={selectedItem} unit={unit} />
            ) : (
              `全部${label}`
            )}
          </SelectValue>
        </SelectTrigger>
        <SelectContent className="max-w-80">
          <SelectItem value={FILTER_ALL} className={itemClassName}>
            全部{label}
          </SelectItem>
          {items.map((item) => (
            <SelectItem
              key={item.name}
              value={item.name}
              className={itemClassName}
            >
              <FilterOptionLabel item={item} unit={unit} />
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  )
}

const itemClassName =
  "px-2 [&>span:first-child]:hidden [&>span:last-child]:min-w-0 [&>span:last-child]:flex-1"

function FilterOptionLabel({ item, unit }: { item: FilterItem; unit: string }) {
  return (
    <span className="flex w-full min-w-0 items-center justify-between gap-3">
      <span className="min-w-0 truncate">{item.name}</span>
      <span className="shrink-0 text-meta text-muted-foreground tabular-nums">
        {item.count} {unit}
      </span>
    </span>
  )
}

interface ClearFiltersButtonProps {
  onClick: () => void
  /** 当前是否有任何条件生效。没有生效时按钮禁用，避免点了没反应的困惑。 */
  active?: boolean
}

export function ClearFiltersButton({
  onClick,
  active = true,
}: ClearFiltersButtonProps) {
  return (
    <button
      type="button"
      onClick={onClick}
      disabled={!active}
      className="w-full rounded-md border px-3 py-2 text-meta text-muted-foreground transition-colors hover:bg-muted hover:text-foreground disabled:pointer-events-none disabled:opacity-40"
    >
      清除筛选
    </button>
  )
}
