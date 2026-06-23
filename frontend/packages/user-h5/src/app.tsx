import { Component, PropsWithChildren } from 'react'
import Taro from '@tarojs/taro'

// Taro 应用入口组件
// - componentDidShow 页面展示时触发（小程序/H5 通用）
// - componentDidHide 页面隐藏时触发
class App extends Component<PropsWithChildren> {

  componentDidMount() {
    // 检查登录状态，从本地存储恢复用户信息
    const token = Taro.getStorageSync('token')
    const username = Taro.getStorageSync('username')
    if (token && username) {
      console.log('已登录用户:', username)
    }
  }

  componentDidShow() {}

  componentDidHide() {}

  render() {
    return this.props.children
  }
}

export default App
