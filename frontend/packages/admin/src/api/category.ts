/**
 * @Description: 分类管理API封装
 */
import BaseApi from './base';

export interface Category {
  id: number;
  parent_id: number;
  name: string;
  level: number;
  sort: number;
  status: number;
  dealer_id: number;
  children?: Category[];
}

export interface SortItem {
  id: number;
  sort: number;
}

class CategoryApi extends BaseApi {
  constructor() {
    super('/admin/category');
  }

  /**
   * 获取分类树
   * @returns 分类树列表
   */
  public async getTree(): Promise<Category[]> {
    return this.get<Category[]>('/tree').catch((err) => {
      console.error('***获取分类树接口请求失败:', err);
      throw err;
    });
  }

  /**
   * 创建分类
   * @param data 分类数据
   * @returns 创建结果
   */
  public async create(data: Partial<Category>): Promise<{ id: number }> {
    return this.post<{ id: number }>('/create', data).catch((err) => {
      console.error('***创建分类接口请求失败:', err);
      throw err;
    });
  }

  /**
   * 更新分类
   * @param id 分类ID
   * @param data 分类数据
   * @returns 更新结果
   */
  public async update(id: number, data: Partial<Category>): Promise<void> {
    return this.put<void>(`/update/${id}`, data).catch((err) => {
      console.error('***更新分类接口请求失败:', err);
      throw err;
    });
  }

  /**
   * 删除分类
   * @param id 分类ID
   * @returns 删除结果
   */
  public async delete(id: number): Promise<void> {
    return super.delete<void>(`/delete/${id}`).catch((err) => {
      console.error('***删除分类接口请求失败:', err);
      throw err;
    });
  }

  /**
   * 拖拽排序
   * @param items 排序项列表
   * @returns 排序结果
   */
  public async sort(items: SortItem[]): Promise<void> {
    return this.post<void>('/sort', { items }).catch((err) => {
      console.error('***分类排序接口请求失败:', err);
      throw err;
    });
  }
}

export const categoryApi = new CategoryApi();
