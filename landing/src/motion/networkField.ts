import * as THREE from 'three'

export function startNetworkField(canvas: HTMLCanvasElement) {
  const renderer = new THREE.WebGLRenderer({ canvas, alpha: true, antialias: true })
  renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 1.5))
  const scene = new THREE.Scene()
  const camera = new THREE.PerspectiveCamera(42, 1, .1, 100)
  camera.position.z = 8
  const group = new THREE.Group()
  scene.add(group)
  const materials: THREE.Material[] = []
  const geometries: THREE.BufferGeometry[] = []
  for (let i = 0; i < 5; i++) {
    const points = Array.from({ length: 90 }, (_, j) => {
      const a = j / 89 * Math.PI * 2
      return new THREE.Vector3(Math.cos(a) * (2.1 + i * .2), Math.sin(a) * (.8 + i * .15), Math.sin(a * 2 + i) * .3)
    })
    const geometry = new THREE.BufferGeometry().setFromPoints(points)
    const material = new THREE.LineBasicMaterial({ color: i % 2 ? 0x9dc9da : 0x42d6ac, transparent: true, opacity: .38 })
    geometries.push(geometry)
    materials.push(material)
    const line = new THREE.Line(geometry, material)
    line.rotation.z = i * .48
    group.add(line)
  }
  let frame = 0
  let last = 0
  let visible = false
  const isVisible = () => visible && !document.hidden
  const resize = () => {
    const width = canvas.clientWidth, height = canvas.clientHeight
    if (!width || !height) return
    renderer.setSize(width, height, false)
    camera.aspect = width / height
    camera.updateProjectionMatrix()
  }
  const draw = (time: number) => {
    frame = 0
    if (!isVisible()) return
    if (time - last >= 33) {
      group.rotation.z = time * .000035
      group.rotation.x = Math.sin(time * .00015) * .18
      renderer.render(scene, camera)
      last = time
    }
    frame = requestAnimationFrame(draw)
  }
  const resume = () => { if (!frame && isVisible()) frame = requestAnimationFrame(draw) }
  const observer = new IntersectionObserver(entries => {
    visible = entries[0].isIntersecting
    resume()
  })
  observer.observe(canvas)
  const size = new ResizeObserver(() => { resize(); resume() })
  size.observe(canvas)
  document.addEventListener('visibilitychange', resume)
  resize()
  resume()
  return () => {
    cancelAnimationFrame(frame)
    observer.disconnect()
    size.disconnect()
    document.removeEventListener('visibilitychange', resume)
    geometries.forEach(geometry => geometry.dispose())
    materials.forEach(material => material.dispose())
    renderer.dispose()
  }
}
