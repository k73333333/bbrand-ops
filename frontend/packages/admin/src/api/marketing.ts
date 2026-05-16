/**
 * @Description: 营销管理API封装
 */
import BaseApi from './base';

export interface Campaign {
  id: number;
  name: string;
  type: number; // 1-满减, 2-折扣, 3-赠品, 4-套餐, 5-分销佣金
  start_time: string;
  end_time: string;
  rules: any; // JSON 格式
  status: number; // 0-未开始, 1-进行中, 2-已结束
  created_at?: string;
  updated_at?: string;
}

export interface CampaignListRes {
  list: Campaign[];
  total: number;
}

class MarketingApi extends BaseApi {
  constructor() {
    super('/admin/marketing');
  }

  /**
   * 获取营销活动列表
   * @param params 分页及过滤参数
   * @returns 列表数据
   */
  public async getList(params: { page: number; size: number; keyword?: string; status?: number }): Promise<CampaignListRes> {
    return this.get<CampaignListRes>('/list', params).catch((err) => {
      console.error('***获取营销活动列表接口请求失败:', err);
      throw err;
    });
  }

  /**
   * 创建营销活动
   * @param data 活动数据
   * @returns 创建结果
   */
  public async create(data: Partial<Campaign>): Promise<{ id: number }> {
    return this.post<{ id: number }>('/create', data).catch((err) => {
      console.error('***创建营销活动接口请求失败:', err);
      throw err;
    });
  }

  /**
   * 更新营销活动
   * @param id 活动ID
   * @param data 活动数据
   * @returns 更新结果
   */
  public async update(id: number, data: Partial<Campaign>): Promise<void> {
    return this.put<void>(`/update/${id}`, data).catch((err) => {
      console.error('***更新营销活动接口请求失败:', err);
      throw err;
    });
  }

  /**
   * 删除营销活动
   * @param id 活动ID
   * @returns 删除结果
   */
  public async delete(id: number): Promise<void> {
    return super.delete<void>(`/delete/${id}`).catch((err) => {
      console.error('***删除营销活动接口请求失败:', err);
      throw err;
    });
  }
}

export const marketingApi = new MarketingApi();
