import type { PointRecordDTO } from "@/api/point"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { EmptyState } from "@/components/common/empty-state"
import { formatDateTime } from "@/lib/date"

/**
 * 积分流水。
 *
 * 正负号用语义色：收入用 `success`，支出用 `destructive`。
 * 不用 green-600 —— 它和主色青绿在色轮上太近，暗色模式下几乎分不开。
 */
export function PointRecordList({ records }: { records: PointRecordDTO[] }) {
  if (records.length === 0) {
    return (
      <EmptyState
        size="sm"
        title="还没有积分记录"
        description="发表点评、点评被点赞都会带来积分"
      />
    )
  }
  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>说明</TableHead>
          <TableHead className="w-24 text-right">积分</TableHead>
          <TableHead className="w-44 text-right">时间</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {records.map((r, i) => (
          <TableRow key={`${r.created_at}-${i}`}>
            <TableCell className="font-medium">{r.description}</TableCell>
            <TableCell
              className={
                r.amount >= 0
                  ? "text-right font-medium text-success tabular-nums"
                  : "text-right font-medium text-destructive tabular-nums"
              }
            >
              {r.amount >= 0 ? `+${r.amount}` : r.amount}
            </TableCell>
            <TableCell className="text-right text-meta text-muted-foreground tabular-nums">
              {formatDateTime(r.created_at)}
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  )
}
