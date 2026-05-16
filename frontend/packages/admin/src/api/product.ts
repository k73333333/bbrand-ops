/**
 * @Description: 商品管理API封装
 */
import BaseApi from './base';

export interface Sku {
  id?: number;
  sku_no: string;
  specs: any;
  price: number;
  stock: number;
}

export interface Product {
  id: number;
  category_id: number;
  name: string;
  description: string;
  content: string;
  status: number;
  is_presale?: boolean;
  presale_time?: string;
  purchase_limit?: number;
  tags?: string;
  skus: Sku[];
  created_at?: string;
  updated_at?: string;
}

export interface ProductListRes {
  list: Product[];
  total: number;
}

class ProductApi extends BaseApi {
  constructor() {
    super('/admin/product');
  }

  /**
   * 获取商品列表
   * @param params 分页及过滤参数
   * @returns 商品列表及总数
   */
  public async getList(params: { page: number; size: number; keyword?: string; category_id?: number }): Promise<ProductListRes> {
    return this.get<ProductListRes>('/list', params).catch((err) => {
      console.error('***获取商品列表接口请求失败:', err);
      throw err;
    });
  }

  /**
   * 获取商品详情
   * @param id 商品ID
   * @returns 商品详情
   */
  public async getInfo(id: number): Promise<Product> {
    return this.get<Product>(`/info/${id}`).catch((err) => {
      console.error('***获取商品详情接口请求失败:', err);
      throw err;
    });
  }

  /**
   * 创建商品
   * @param data 商品数据
   * @returns 创建结果
   */
  public async create(data: Partial<Product>): Promise<{ id: number }> {
    return this.post<{ id: number }>('/create', data).catch((err) => {
      console.error('***创建商品接口请求失败:', err);
      throw err;
    });
  }

  /**
   * 更新商品
   * @param id 商品ID
   * @param data 商品数据
   * @returns 更新结果
   */
  public async update(id: number, data: Partial<Product>): Promise<void> {
    return this.put<void>(`/update/${id}`, data).catch((err) => {
      console.error('***更新商品接口请求失败:', err);
      throw err;
    });
  }

  /**
   * 删除商品
   * @param id 商品ID
   * @returns 删除结果
   */
  public async delete(id: number): Promise<void> {
    return super.delete<void>(`/delete/${id}`).catch((err) => {
      console.error('***删除商品接口请求失败:', err);
      throw err;
    });
  }

  /**
   * 设置指定经销商商品管控规则
   * @param data 规则数据
   * @returns 设置结果
   */
  public async setDistributorRule(data: { spu_id: number; distributor_id: number; status: number; purchase_limit?: number }): Promise<void> {
    return this.post<void>('/distributor-rule', data).catch((err) => {
      console.error('***设置经销商商品管控规则接口请求失败:', err);
      throw err;
    });
  }
}

export const productApi = new ProductApi();
