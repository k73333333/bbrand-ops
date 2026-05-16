/**
 * @Description: 经销商 API 接口封装
 */
import BaseApi from './base';

/**
 * 经销商信息接口类型定义
 */
export interface DistributorInfo {
  id: number;
  level_id: number;
  parent_id: number;
  account_name: string;
  company_name: string;
  contact_person: string;
  contact_phone: string;
  status: number; // 1-正常, 2-冻结
  region_code: string;
  allowed_regions: string; // JSON 字符串
  can_modify_price: boolean;
  can_view_cost: boolean;
  created_at?: string;
  updated_at?: string;
}

/**
 * 经销商 API 类
 * 继承自 BaseApi，实现对经销商业务的所有请求接口
 */
class DistributorApi extends BaseApi {
  constructor() {
    super('/api/admin/distributor');
  }

  /**
   * 获取经销商列表
   * @param {Object} params 查询参数
   * @param {number} params.page 当前页码
   * @param {number} params.size 每页条数
   * @param {string} [params.keyword] 搜索关键字（账号或公司名）
   * @param {number} [params.status] 状态筛选
   * @returns {Promise<{list: DistributorInfo[], total: number}>}
   */
  public async getList(params: { page: number; size: number; keyword?: string; status?: number; parent_id?: number }): Promise<{ list: DistributorInfo[]; total: number }> {
    return this.get<{ list: DistributorInfo[]; total: number }>('/list', params).catch((err) => {
      console.error('***获取经销商列表接口请求失败', err);
      throw err;
    });
  }

  /**
   * 创建经销商账号
   * @param {Partial<DistributorInfo> & {password?: string}} data 经销商数据
   * @returns {Promise<{id: number}>} 返回新创建的ID
   */
  public async createDistributor(data: Partial<DistributorInfo> & { password?: string }): Promise<{ id: number }> {
    return this.post<{ id: number }>('/create', data).catch((err) => {
      console.error('***创建经销商接口请求失败', err);
      throw err;
    });
  }

  /**
   * 更新经销商账号信息
   * @param {number} id 经销商ID
   * @param {Partial<DistributorInfo> & {password?: string}} data 经销商数据
   * @returns {Promise<null>}
   */
  public async updateDistributor(id: number, data: Partial<DistributorInfo> & { password?: string }): Promise<null> {
    return this.put<null>(`/update/${id}`, { id, ...data }).catch((err) => {
      console.error('***更新经销商接口请求失败', err);
      throw err;
    });
  }

  /**
   * 变更经销商状态（如冻结/解冻）
   * @param {number} id 经销商ID
   * @param {number} status 目标状态：1-正常, 2-冻结
   * @returns {Promise<null>}
   */
  public async updateStatus(id: number, status: number): Promise<null> {
    return this.put<null>(`/status/${id}`, { id, status }).catch((err) => {
      console.error('***更新经销商状态接口请求失败', err);
      throw err;
    });
  }

  /**
   * 删除经销商账号
   * @param {number} id 经销商ID
   * @returns {Promise<null>}
   */
  public async deleteDistributor(id: number): Promise<null> {
    return this.delete<null>(`/delete/${id}`).catch((err) => {
      console.error('***删除经销商接口请求失败', err);
      throw err;
    });
  }
}

export default new DistributorApi();
