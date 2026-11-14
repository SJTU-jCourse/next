/** 筛选器常量与共享类型。与组件分开存放，避免组件文件同时导出常量。 */

import type { FilterItem } from "@/api/types"

/** 表示"全部"的哨兵值。用不可能出现在数据里的字符串，避免和真实值冲突。 */
export const FILTER_ALL = "__all__"

export type { FilterItem }
