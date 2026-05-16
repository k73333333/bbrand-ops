/**
 * @Description: 基础API类，提供通用请求方法
 */
import request from '../utils/request'; // 假设存在全局请求实例

export default class BaseApi {
  protected prefix: string;

  constructor(prefix: string) {
    this.prefix = prefix;
  }

  /**
   * GET请求封装
   * @param url 请求路径
   * @param params 查询参数
   * @returns Promise
   */
  protected async get<T>(url: string, params?: any): Promise<T> {
    try {
      const res = await request.get<any, { code: number; data: T; msg: string }>(`${this.prefix}${url}`, { params });
      if (res.code === 200) {
        return res.data;
      }
      throw new Error(res.msg || '请求失败');
    } catch (error) {
      console.error(`[BaseApi] GET ${url} 请求失败:`, error);
      throw error;
    }
  }

  /**
   * POST请求封装
   * @param url 请求路径
   * @param data 请求体
   * @returns Promise
   */
  protected async post<T>(url: string, data?: any): Promise<T> {
    try {
      const res = await request.post<any, { code: number; data: T; msg: string }>(`${this.prefix}${url}`, data);
      if (res.code === 200) {
        return res.data;
      }
      throw new Error(res.msg || '请求失败');
    } catch (error) {
      console.error(`[BaseApi] POST ${url} 请求失败:`, error);
      throw error;
    }
  }

  /**
   * PUT请求封装
   * @param url 请求路径
   * @param data 请求体
   * @returns Promise
   */
  protected async put<T>(url: string, data?: any): Promise<T> {
    try {
      const res = await request.put<any, { code: number; data: T; msg: string }>(`${this.prefix}${url}`, data);
      if (res.code === 200) {
        return res.data;
      }
      throw new Error(res.msg || '请求失败');
    } catch (error) {
      console.error(`[BaseApi] PUT ${url} 请求失败:`, error);
      throw error;
    }
  }

  /**
   * DELETE请求封装
   * @param url 请求路径
   * @returns Promise
   */
  protected async delete<T>(url: string): Promise<T> {
    try {
      const res = await request.delete<any, { code: number; data: T; msg: string }>(`${this.prefix}${url}`);
      if (res.code === 200) {
        return res.data;
      }
      throw new Error(res.msg || '请求失败');
    } catch (error) {
      console.error(`[BaseApi] DELETE ${url} 请求失败:`, error);
      throw error;
    }
  }
}
