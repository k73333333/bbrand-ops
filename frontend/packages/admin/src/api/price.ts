/**
 * @Description: 价格管理相关接口 API 类
 */
import BaseApi from './base';

class PriceApi extends BaseApi {
  constructor() {
    super('/api/admin/price');
  }

  /**
   * 获取价格列表
   * @param params 查询参数 { page, size, sku_id, type }
   * @returns 价格列表数据
   */
  async getPriceList(params: { page?: number; size?: number; sku_id?: number; type?: number }) {
    return this.get<any>('/list', params).catch((error) => {
      console.error('获取价格列表接口请求失败');
      throw error;
    });
  }

  /**
   * 设置/调整价格
   * @param data 价格数据 { sku_id, type, price, min_qty, start_time, end_time, operator, reason }
   * @returns 成功状态
   */
  async setPrice(data: { sku_id: number; type: number; price: number; min_qty?: number; start_time?: string; end_time?: string; operator: string; reason?: string }) {
    return this.post<any>('/set', data).catch((error) => {
      console.error('设置价格接口请求失败');
      throw error;
    });
  }

  /**
   * 获取调价日志
   * @param params 查询参数 { page, size, sku_id }
   * @returns 日志列表数据
   */
  async getPriceLog(params: { page?: number; size?: number; sku_id?: number }) {
    return this.get<any>('/log', params).catch((error) => {
      console.error('获取调价日志接口请求失败');
      throw error;
    });
  }
}

export default new PriceApi();
