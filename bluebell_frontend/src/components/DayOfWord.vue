<template>
	<div class="word-of-day" @click="getWordOfDay" :title="wordOfDay">{{ wordOfDay }}</div>
</template>

<script>
export default {
	name: "DayOfWord",
	data() {
		return {
			wordOfDay: '',
		};
	},
	created() {
		this.getWordOfDay();
	},
	methods: {
		async getWordOfDay() {
			try {
				// 使用 fetch 直接获取文本，避免 CORS 问题
				const response = await fetch('https://v.api.aa1.cn/api/yiyan/index.php', {
					method: 'GET',
					mode: 'cors',
					headers: {
						'Accept': 'text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8'
					}
				});
				const text = await response.text();
				const reg = /<p>(.*?)<\/p>/;
				const match = text.match(reg);
				if (match && match[1]) {
					this.wordOfDay = match[1];
				} else {
					this.wordOfDay = '今日格言：如果没有奇迹，那就去创造！';
				}
			} catch (error) {
				console.error('获取每日格言失败:', error);
				// 如果 API 失败，使用默认格言
				this.wordOfDay = '今日格言：如果没有奇迹，那就去创造！';
			}
		},
	}

}
</script>

<style lang="less" scoped>
.word-of-day {
	width: 100%;
	line-height: 32px;
	font-size: 14px;
	background-image: linear-gradient(to right, orange, purple);
	-webkit-background-clip: text;
	color: transparent;
	text-align: center;
	cursor: pointer;
	margin-left: 1rem;
}
</style>