/**
 * @Description: 仓库及库存管理相关接口 API 类
 */
import BaseApi from './base';

class WarehouseApi extends BaseApi {
  constructor() {
    // 因为仓库和库存的 prefix 不完全一样，所以我们在这里传空，在方法里写全路径
    super('/api/admin');
  }

  // ================= 仓库管理 =================

  /**
   * 获取仓库列表
   * @param params 查询参数 { page, size, keyword }
   * @returns 仓库列表数据
   */
  async getWarehouseList(params: { page?: number; size?: number; keyword?: string }) {
    return this.get<any>('/warehouse/list', params).catch((error) => {
      console.error('获取仓库列表接口请求失败');
      throw error;
    });
  }

  /**
   * 创建仓库
   * @param data 仓库数据 { name, location, manager, contact, status }
   * @returns 成功状态
   */
  async createWarehouse(data: { name: string; location?: string; manager?: string; contact?: string; status?: number }) {
    return this.post<any>('/warehouse/create', data).catch((error) => {
      console.error('创建仓库接口请求失败');
      throw error;
    });
  }

  /**
   * 更新仓库
   * @param id 仓库ID
   * @param data 仓库数据
   * @returns 成功状态
   */
  async updateWarehouse(id: number, data: { name: string; location?: string; manager?: string; contact?: string; status?: number }) {
    return this.put<any>(`/warehouse/update/${id}`, data).catch((error) => {
      console.error('更新仓库接口请求失败');
      throw error;
    });
  }

  /**
   * 删除仓库
   * @param id 仓库ID
   * @returns 成功状态
   */
  async deleteWarehouse(id: number) {
    return this.delete<any>(`/warehouse/delete/${id}`).catch((error) => {
      console.error('删除仓库接口请求失败');
      throw error;
    });
  }

  // ================= 库存管理 =================

  /**
   * 获取库存列表
   * @param params 查询参数 { page, size, warehouse_id, sku_id }
   * @returns 库存列表数据
   */
  async getInventoryList(params: { page?: number; size?: number; warehouse_id?: number; sku_id?: number }) {
    return this.get<any>('/inventory/list', params).catch((error) => {
      console.error('获取库存列表接口请求失败');
      throw error;
    });
  }

  /**
   * 设置预警库存
   * @param data { id, warning_stock }
   * @returns 成功状态
   */
  async setWarningStock(data: { id: number; warning_stock: number }) {
    return this.put<any>('/inventory/warning', data).catch((error) => {
      console.error('设置预警库存接口请求失败');
      throw error;
    });
  }

  /**
   * 库存流转操作（入库/出库/调拨/盘点/退换货）
   * @param data 流转数据
   * @returns 成功状态
   */
  async inventoryFlow(data: {
    warehouse_id: number;
    target_warehouse_id?: number;
    sku_id: number;
    type: number;
    quantity: number;
    operator: string;
    remark?: string;
  }) {
    return this.post<any>('/inventory/flow', data).catch((error) => {
      console.error('库存流转接口请求失败');
      throw error;
    });
  }

  /**
   * 获取库存流转日志
   * @param params 查询参数 { page, size, warehouse_id, sku_id }
   * @returns 日志列表
   */
  async getInventoryFlowList(params: { page?: number; size?: number; warehouse_id?: number; sku_id?: number }) {
    return this.get<any>('/inventory/flow/list', params).catch((error) => {
      console.error('获取库存流转日志接口请求失败');
      throw error;
    });
  }
}

export default new WarehouseApi();
