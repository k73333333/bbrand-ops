// Taro 生产环境配置
module.exports = {
  env: {
    NODE_ENV: '"production"'
  },
  defineConstants: {},
  mini: {},
  h5: {
    /**
     * 如果 h5 端编译后体积过大，可以使用 webpack-bundle-analyzer 对打包体积进行分析。
     * @docs https://taro-docs.jd.com/docs/h5#打包体积优化
     */
    // webpackChain(chain) {
    //   chain.plugin('analyzer').use(require('webpack-bundle-analyzer').BundleAnalyzerPlugin, []);
    // }
  }
}
