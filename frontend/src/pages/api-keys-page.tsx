import { useState } from "react"
import { RiAddLine } from "@remixicon/react"
import { ApiKeyCreateDialog } from "@/components/api-key/api-key-create-dialog"
import { ApiKeyTable } from "@/components/api-key/api-key-table"
import { PageHeader } from "@/components/common/page-header"
import { SectionHeader } from "@/components/common/section-header"
import { PageShell } from "@/components/layout/page-shell"
import { PageTitle } from "@/components/common/page-title"
import { Button } from "@/components/ui/button"
import { useAuth } from "@/contexts/auth-context"
import {
  useApiKeys,
  useCreateApiKey,
  useDeleteApiKey,
} from "@/hooks/use-api-key"

export function ApiKeysPage() {
  const { user } = useAuth()
  const { data: apiKeys = [], isLoading } = useApiKeys(!!user)
  const createMutation = useCreateApiKey()
  const deleteMutation = useDeleteApiKey()

  const [isCreateOpen, setIsCreateOpen] = useState(false)

  return (
    <>
      <PageTitle>API Keys</PageTitle>
      <PageShell>
        <PageHeader
          title="API Keys"
          description="用于脚本或外部工具访问选课社区接口，请定期清理不再使用的 Key"
          className="mb-6"
        />

        <ApiKeyCreateDialog
          open={isCreateOpen}
          onOpenChange={setIsCreateOpen}
          onCreate={(cmd) => createMutation.mutateAsync(cmd)}
          isCreating={createMutation.isPending}
          title="新建 API Key"
          description="创建成功后明文仅显示一次。"
          nameInputID="api-key-name"
          namePlaceholder="例如：本地脚本"
        />

        <section>
          <SectionHeader
            title="我创建的 Key"
            meta={apiKeys.length > 0 ? `${apiKeys.length} 个` : undefined}
            actions={
              <Button size="sm" onClick={() => setIsCreateOpen(true)}>
                <RiAddLine data-icon="inline-start" />
                新建
              </Button>
            }
            className="mb-4"
          />

          <ApiKeyTable
            apiKeys={apiKeys}
            isLoading={isLoading}
            isDeleting={deleteMutation.isPending}
            emptyText="还没有创建 API Key"
            deleteAriaLabel="删除 API Key"
            deleteDialogTitle="删除 API Key"
            deleteDialogDescription="删除后使用该 key 的请求会立即失效。"
            deleteActionLabel="删除"
            onDelete={(id) => deleteMutation.mutateAsync(id)}
          />
        </section>
      </PageShell>
    </>
  )
}
