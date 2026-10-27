<script setup>
import { ref } from 'vue'
import { site } from '../config/site.js'
import { useLanguage } from '../composables/useLanguage.js'
const revealed = defineModel('revealed', { type: Boolean, default: false })
const { locale } = useLanguage()
const ui = (zh, en) => locale.value === 'zh' ? zh : en
const failed = ref(false)
</script>
<template>
  <article class="wk-about">
    <header class="wk-about-profile">
      <div class="wk-about-avatar"><img v-if="!failed" :src="site.avatarUrl" alt="gulf code" @error="failed = true" /><span v-else>g.</span></div>
      <div><span class="wk-about-eyebrow">hello, world</span><h2>gulf code<span>.</span></h2><p>Computer Science · {{ ui('学习者', 'learner') }}</p><p class="wk-about-subtitle">{{ ui('代码、初音未来，以及互联网的有趣角落。', 'Code, Hatsune Miku, and curious corners of the internet.') }}</p></div>
    </header>
    <div class="wk-about-details" tabindex="0" :aria-label="ui('个人详细介绍，可滚动', 'About details, scrollable')">
      <section><h3>ABOUT ME</h3><p>hi, I’m gulf code, a weeb and <button class="wk-spoiler" :class="{ 'is-revealed': revealed }" :aria-label="revealed ? 'larper' : ui('揭开隐藏介绍', 'Reveal hidden introduction')" :aria-expanded="revealed" @click="revealed = true"><span :aria-hidden="!revealed">larper</span></button>.</p><p>{{ ui('这里存放我的项目、学习记录和偶尔冒出来的想法。喜欢把课堂里的知识做成可以运行的东西，也喜欢在互联网里发现一些奇怪又有意思的作品。', 'This is a home for my projects, learning notes, and occasional ideas. I like turning things from class into things that run, and finding strange, interesting work on the internet.') }}</p></section>
      <section><h3>LEARNING</h3><p class="wk-about-field">Computer Science</p><p>{{ ui('在课程、实验和个人项目之间慢慢建立自己的理解。这个博客也是其中一个正在进行的项目。', 'Building understanding through courses, experiments, and personal projects. This blog is one of those ongoing projects.') }}</p></section>
      <section><h3>OFF THE TERMINAL</h3><ul><li>Hatsune Miku / 初音未来</li><li>{{ ui('Meme 与互联网小众文化', 'Memes and internet subcultures') }}</li><li>{{ ui('OtoMAD、音乐与影像创作', 'OtoMAD, music, and video') }}</li></ul></section>
      <section><h3>SAY HELLO</h3><p>{{ ui('聊项目、分享作品，或只是打个招呼。', 'Talk projects, share something you made, or just say hello.') }}</p><a class="wk-about-email" :href="`mailto:${site.email}`">{{ site.email }} ↗</a></section>
      <p class="wk-about-draft">{{ ui('简介草稿 · 内容会继续更新', 'Profile draft · a work in progress') }}</p>
    </div>
  </article>
</template>
