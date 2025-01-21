<!DOCTYPE html>
<html lang=en>
<head>
<title>Dany Shaanan</title>
<meta http-equiv='Content-Type' content='text/html; charset=utf-8' />
<meta name='googlebot' content='noarchive' />
<meta name='robots'    content='noarchive, nosnippet' />
<meta name='description' content='Dany Shaanan' />

<style>
*             { box-sizing: border-box; -moz-box-sizing: border-box; }
body          { color: #020; max-width: 1000px; margin: 50px; font-size: 16px; font-family: monospace; }
h1            { text-shadow: 1px 1px 1px #777; font-size: 36px; margin-top: .5px; margin-bottom: .5em; }
img           { border: 1px #020 solid; }
hr            { margin-top: 2em; margin-bottom: 2em; }
canvas#footer { position: fixed; bottom: 0px; right: 0px; width: 300px; height: 300px; }

a:link,a:visited,a:active { color: #840; text-decoration: underline; }
a:hover                   { color: #840; text-decoration: none; }

</style>
</head>


<body>

<a href='/' alt='home'><img src='img/me.jpg' border='1px' width=250px /></a>
<h1>Dany Shaanan</h1>
<a href='https://www.linkedin.com/in/danyshaanan'>LinkedIn</a> ||
<!-- <a href='https://twitter.com/danyshaanan'>Twitter</a> || -->
<a href='https://github.com/danyshaanan'>Github</a><br />
<hr />
<a target='_blank' href='http://0qp0.com'>0qp0.com</a> - Multiuser pixel art drawing board<br />
<a target='_blank' href='https://1-1i.com'>1-1i.com</a> - Mathematical visualizations explained and rendered in code<br />
<a target='_blank' href='https://gist.im'>gist.im</a> - MarkDown Gist renderer<br />
<a target='_blank' href='http://reversemd5.com'>reversemd5.com</a> - MD5 calculator and reverser<br />
<!-- <a target='_blank' href='https://kof.im'>kof.im</a> - Experiment in voice recognition<br /> -->
<a target='_blank' href='https://oct82.com'>oct82.com</a><br />
<hr />
<div class='cursorBased'>
  Interactive visualisation of a fractal tree<br />
  <a target='_blank' href='playground/tree'><img src='img/thumbs/tree.png' /></a><br /><br />
</div>
<div>
  Interactive simulator of Langton's Ant and varients<br />
  <a target='_blank' href='playground/langtons_ant'><img src='img/thumbs/langton.png' /></a><br /><br />
</div>
<div>
  Interactive animation of different L-systems<br />
  <a target='_blank' href='playground/l-systems'><img src='img/thumbs/lsystems.png' /></a><br /><br />
</div>
<div class='cursorBased'>
  Interactive animation of gears<br />
  <a target='_blank' href='playground/gears'><img src='img/thumbs/gears.png' /></a><br /><br />
</div>
<div>
  Photos from my defunct Instagram and Twitter<br />
  <a target='_blank' href='photos'><img src='img/thumbs/photos.jpg' /></a><br /><br />
</div>
<div>
  Avalon 2048 - A videoclip for the postrock band <a target='_blank' href='https://www.avaloners.com'>Avalon</a><br />
  <a target='_blank' href="https://vimeo.com/56418889"><img src='img/thumbs/avalon_2048.png' /></a><br /><br />
</div>
<div>
  A Flash animation created with my brother<br />
  <a target='_blank' href="https://vimeo.com/56594448"><img src='img/thumbs/morph.png' /></a><br /><br />
</div>
<div>
  My brother's site<br />
  <a target='_blank' href='http://urishaanan.com'><img src='img/thumbs/uri.png' /></a><br /><br />
</div>

<hr />

<h1>Solve the Rubik's cube</h1>
This is not a step-by-step guide, this is a challenge:
<img src='img/rubik.png' style='border: 0;'/><br />
From left to right:
<ul>
  <li>Switch two edges, but the top layer will be scrambled</li>
  <li>A mirror</li>
  <li>Switch two edges, but corners in the top layer will be scrambled</li>
  <li>Switch three corners</li>
  <li>A mirror</li>
  <li>Rotate two corners in place</li>
</ul>


<canvas id='footer' width='300px' height='300px'></canvas>

<script type='text/javascript'>
'use strict'

const trig = [Math.cos, Math.sin]

const Branch = (ctx, d, arr = d && [Branch(ctx, d - 1), Branch(ctx, d - 1)]) => (start, l, ratio, alpha, delta) => {
  if (!arr) return
  const end = start.map((v, i) => v + l * trig[i](alpha))
  ;(ctx.beginPath(), ctx.moveTo(...start), ctx.lineTo(...end), ctx.stroke())
  arr[0](end, ratio * l, ratio, alpha + delta, delta)
  arr[1](end, ratio * l, ratio, alpha - delta, delta)
}

const Tree = (ctx, x, y, alpha, branch = Branch(ctx, 8)) => scrollPart => {
  ctx.clearRect(0, 0, x, y)
  const sinc = Math.sin(Math.PI * scrollPart)
  if (sinc >= 0.01) branch([x, y], 100 + 10 * sinc, 0.57 * sinc, alpha, 1 - 0.25 * sinc)
}

if (window.ontouchstart || window.onmsgesturechange) {
  $('.cursorBased').hide()
} else {
  const el = document.documentElement
  const tree = Tree(document.querySelector('#footer').getContext('2d'), 300, 300, 5 * Math.PI / 4)
  window.onscroll = _ => tree(el.scrollTop / (el.scrollHeight - el.clientHeight))
}

</script>

<script>
  (function(i,s,o,g,r,a,m){i['GoogleAnalyticsObject']=r;i[r]=i[r]||function(){
  (i[r].q=i[r].q||[]).push(arguments)},i[r].l=1*new Date();a=s.createElement(o),
  m=s.getElementsByTagName(o)[0];a.async=1;a.src=g;m.parentNode.insertBefore(a,m)
  })(window,document,'script','//www.google-analytics.com/analytics.js','ga');
  ga('create', 'UA-37601688-1', 'auto');
  ga('send', 'pageview');
</script>

</body>
</html>
