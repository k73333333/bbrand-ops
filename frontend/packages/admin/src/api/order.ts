/*
 * @Author: fukaidong qiji777@yeah.net
 * @Date: 2026-05-18
 * @LastEditors: fukaidong qiji777@yeah.net
 * @LastEditTime: 2026-05-18
 * @Description: 订单及风控管理 API 封装
 */
import BaseApi from './base';

export interface OrderItem {
  id?: number;
  sku_id: number;
  quantity: number;
  unit_price: number;
  sub_total?: number;
}

export interface Order {
  id: number;
  order_no: string;
  distributor_id: number;
  total_amount: number;
  pay_status: number;
  order_status: number;
  remark: string;
  created_at?: string;
  updated_at?: string;
}

export interface RiskLog {
  id: number;
  distributor_id: number;
  rule_id: number;
  intercept_reason: string;
  order_snapshot: string;
  created_at?: string;
}

class OrderApi extends BaseApi {
  constructor() {
    super('/api/admin/order'); // 管理端订单前缀
  }

  /**
   * 提交采购订单（经销商端调用，此处为后台模拟或透传）
   * @param data 订单明细
   */
  public async submitOrder(data: { distributor_id: number; items: OrderItem[]; remark?: string }): Promise<void> {
    return this.post<void>('/api/dealer/order/submit', data).catch((err) => {
      console.error('***提交采购订单接口请求失败', err);
      throw err;
    });
  }

  /**
   * 获取订单列表
   * @param params 查询参数
   */
  public async getList(params: { page: number; size: number; distributor_id?: number }): Promise<{ list: Order[]; total: number }> {
    return this.get<{ list: Order[]; total: number }>('/list', params).catch((err) => {
      console.error('***获取订单列表接口请求失败', err);
      throw err;
    });
  }

  /**
   * 获取风控日志列表
   * @param params 查询参数
   */
  public async getRiskLogs(params: { page: number; size: number }): Promise<{ list: RiskLog[]; total: number }> {
    return this.get<{ list: RiskLog[]; total: number }>('/api/admin/risk/logs', params).catch((err) => {
      console.error('***获取风控日志接口请求失败', err);
      throw err;
    });
  }
}

export default new OrderApi();
