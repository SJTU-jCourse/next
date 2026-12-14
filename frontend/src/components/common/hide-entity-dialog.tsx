import { useState, type SyntheticEvent } from "react"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"

interface HideEntityDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  hidden: boolean
  hiddenReason?: string
  hideTitle: string
  hideDescription: string
  unhideTitle: string
  unhideDescription: string
  reasonPlaceholder: string
  hideSubmitLabel: string
  unhideSubmitLabel: string
  onHide: (reason: string) => Promise<unknown>
  onUnhide: () => Promise<unknown>
}

export function HideEntityDialog({
  open,
  onOpenChange,
  hidden,
  hiddenReason,
  hideTitle,
  hideDescription,
  unhideTitle,
  unhideDescription,
  reasonPlaceholder,
  hideSubmitLabel,
  unhideSubmitLabel,
  onHide,
  onUnhide,
}: HideEntityDialogProps) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <HideEntityForm
          key={`${open ? `${hidden}-${hiddenReason ?? ""}` : "closed"}`}
          hidden={hidden}
          hiddenReason={hiddenReason}
          hideTitle={hideTitle}
          hideDescription={hideDescription}
          unhideTitle={unhideTitle}
          unhideDescription={unhideDescription}
          reasonPlaceholder={reasonPlaceholder}
          hideSubmitLabel={hideSubmitLabel}
          unhideSubmitLabel={unhideSubmitLabel}
          onHide={onHide}
          onUnhide={onUnhide}
          onOpenChange={onOpenChange}
        />
      </DialogContent>
    </Dialog>
  )
}

function HideEntityForm({
  hidden,
  hiddenReason,
  hideTitle,
  hideDescription,
  unhideTitle,
  unhideDescription,
  reasonPlaceholder,
  hideSubmitLabel,
  unhideSubmitLabel,
  onHide,
  onUnhide,
  onOpenChange,
}: Omit<HideEntityDialogProps, "open">) {
  const [reason, setReason] = useState("")
  const [error, setError] = useState<string | null>(null)
  const [pending, setPending] = useState(false)

  async function handleSubmit(e: SyntheticEvent<HTMLFormElement>) {
    e.preventDefault()
    setError(null)
    const trimmed = reason.trim()
    if (!hidden && !trimmed) {
      setError("请填写隐藏原因")
      return
    }
    setPending(true)
    try {
      if (hidden) {
        await onUnhide()
      } else {
        await onHide(trimmed)
      }
      onOpenChange(false)
    } catch (err) {
      setError(err instanceof Error ? err.message : "操作失败")
    } finally {
      setPending(false)
    }
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-4">
      <DialogHeader>
        <DialogTitle>{hidden ? unhideTitle : hideTitle}</DialogTitle>
        <DialogDescription>
          {hidden ? unhideDescription : hideDescription}
        </DialogDescription>
      </DialogHeader>

      {hidden ? (
        <div className="rounded-md border bg-muted/40 px-3 py-2 text-sm">
          <span className="text-muted-foreground">隐藏原因：</span>
          <span className="whitespace-pre-wrap">
            {(hiddenReason ?? "").trim() || "未填写"}
          </span>
        </div>
      ) : (
        <div className="space-y-2">
          <Label htmlFor="hide-entity-reason">隐藏原因</Label>
          <Textarea
            id="hide-entity-reason"
            value={reason}
            onChange={(e) => setReason(e.target.value)}
            rows={4}
            className="resize-y text-sm"
            placeholder={reasonPlaceholder}
          />
        </div>
      )}

      {error && (
        <p className="text-sm text-destructive" role="alert">
          {error}
        </p>
      )}

      <DialogFooter>
        <Button
          type="button"
          variant="ghost"
          onClick={() => onOpenChange(false)}
        >
          取消
        </Button>
        <Button
          type="submit"
          variant={hidden ? "default" : "destructive"}
          disabled={pending}
        >
          {pending ? "处理中..." : hidden ? unhideSubmitLabel : hideSubmitLabel}
        </Button>
      </DialogFooter>
    </form>
  )
}
