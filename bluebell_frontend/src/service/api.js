
import axios from 'axios';
axios.defaults.baseURL = "/api/v1/";
axios.interceptors.request.use((config) => {
  let loginResult = JSON.parse(localStorage.getItem("loginResult"));	// 解析从localStorage里拿出的loginResult
  if (loginResult) { 
	const token = loginResult.access_token		// 取出accessToken
	config.headers.Authorization = `Bearer ${token}`;	// 将accessToken放入到请求头里
  }
  return config;
}, (error) => {
	return Promise.reject(error);
});

axios.interceptors.response.use(
	response => {
		if (response.status === 200) {
			// 即使状态码是200，如果业务代码不是1000，也应该正常返回，让业务层处理
			return Promise.resolve(response.data);
		} else {
			return Promise.reject(response.data);
		}
	},
	(error) => {
		// 处理HTTP错误响应
		if (error.response && error.response.data) {
			return Promise.reject(error.response.data);
		}
		return Promise.reject(error);
	}
);

export default axios;