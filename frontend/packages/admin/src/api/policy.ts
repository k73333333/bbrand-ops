/*
 * @Author: fukaidong qiji777@yeah.net
 * @Date: 2026-05-18
 * @LastEditors: fukaidong qiji777@yeah.net
 * @LastEditTime: 2026-05-18
 * @Description: .经销商政策、考核与招商 API 封装
 */
import BaseApi from './base';

export interface DealerPolicy {
  id: number;
  level_id: number;
  policy_type: number; // 1-年度任务, 2-月度指标
  target_amount: number;
  rebate_rate: number;
  status: number;
}

export interface JoinApplication {
  id: number;
  company_name: string;
  contact_person: string;
  contact_phone: string;
  region_code: string;
  status: number; // 0-待审核, 1-通过, 2-拒绝
  remark: string;
}

class PolicyApi extends BaseApi {
  constructor() {
    super('/api/admin/policy');
  }

  /**
   * 获取政策列表
   */
  public async getPolicyList(params: { page: number; size: number }): Promise<{ list: DealerPolicy[]; total: number }> {
    return this.get<{ list: DealerPolicy[]; total: number }>('/list', params).catch((err) => {
      console.error('***获取政策列表接口请求失败', err);
      throw err;
    });
  }

  /**
   * 创建经销商政策
   */
  public async createPolicy(data: Partial<DealerPolicy>): Promise<void> {
    return this.post<void>('/create', data).catch((err) => {
      console.error('***创建政策接口请求失败', err);
      throw err;
    });
  }

  /**
   * 获取招商申请列表
   */
  public async getApplicationList(params: { page: number; size: number; status?: number }): Promise<{ list: JoinApplication[]; total: number }> {
    return this.get<{ list: JoinApplication[]; total: number }>('/api/admin/join/list', params).catch((err) => {
      console.error('***获取招商申请列表接口请求失败', err);
      throw err;
    });
  }

  /**
   * 审核招商申请
   */
  public async auditApplication(id: number, status: number, remark?: string): Promise<void> {
    return this.post<void>('/api/admin/join/audit', { id, status, remark }).catch((err) => {
      console.error('***审核招商申请接口请求失败', err);
      throw err;
    });
  }
}

export default new PolicyApi();
