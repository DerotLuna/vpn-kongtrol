import * as THREE from 'three'

// All labels are fictional examples (RFC 5737 / RFC 2606), never visitor data.
export function startNetwork(element: HTMLElement): () => void {
  const host = element.querySelector<HTMLElement>('.network-canvas')
  if (!host) return () => {}
  let renderer: THREE.WebGLRenderer
  try {
    renderer = new THREE.WebGLRenderer({ alpha: true, antialias: false, powerPreference: 'low-power' })
  } catch { return () => {} }
  renderer.setPixelRatio(Math.min(devicePixelRatio, 1.5))
  host.append(renderer.domElement)
  const scene = new THREE.Scene()
  const camera = new THREE.PerspectiveCamera(40, 2, 0.1, 100)
  camera.position.z = 18
  const color = new THREE.Color('#42d6ac')
  const group = new THREE.Group()
  scene.add(group)
  const nodeGeometry = new THREE.SphereGeometry(0.12, 10, 8)
  const nodeMaterial = new THREE.MeshBasicMaterial({ color })
  const nodes = Array.from({ length: 14 }, (_, i) => {
    const mesh = new THREE.Mesh(nodeGeometry, nodeMaterial)
    const angle = (i / 14) * Math.PI * 2
    mesh.position.set(Math.cos(angle) * 8, Math.sin(angle) * 3, Math.sin(i * 2) * 2)
    group.add(mesh)
    return mesh
  })
  const links = new Float32Array(nodes.length * 6)
  const linkGeometry = new THREE.BufferGeometry()
  linkGeometry.setAttribute('position', new THREE.BufferAttribute(links, 3))
  const linkMaterial = new THREE.LineBasicMaterial({ color, transparent: true, opacity: 0.34 })
  group.add(new THREE.LineSegments(linkGeometry, linkMaterial))

  const textures: THREE.CanvasTexture[] = []
  const labels = ['0', '1', '192.0.2.14', '198.51.100.8', '203.0.113.21', 'api.example', 'docs.example']
  const materials = labels.map(label => {
    const canvas = document.createElement('canvas')
    canvas.width = 256; canvas.height = 64
    const ctx = canvas.getContext('2d')!
    ctx.fillStyle = '#79e4c3'
    ctx.font = '32px monospace'
    ctx.fillText(label, 4, 42)
    const texture = new THREE.CanvasTexture(canvas)
    textures.push(texture)
    return new THREE.SpriteMaterial({ map: texture, transparent: true, opacity: 0.65, depthWrite: false })
  })
  const rain = Array.from({ length: 30 }, (_, i) => {
    const sprite = new THREE.Sprite(materials[i % materials.length])
    sprite.position.set((i * 5.77 % 40) - 20, (i * 3.31 % 12) - 6, -2)
    sprite.scale.set(4.8, 1.2, 1)
    scene.add(sprite)
    return sprite
  })
  let frame = 0, last = 0, time = 0, active = false, dead = false
  const pointer = { x: 0, y: 0, dragging: false, selected: 0 }
  const raycaster = new THREE.Raycaster()
  const plane = new THREE.Plane(new THREE.Vector3(0, 0, 1), 0)
  const nearestNode = () => {
    const { width, height } = host.getBoundingClientRect()
    let nearest = -1, distance = 18
    nodes.forEach((node, index) => {
      const point = node.getWorldPosition(new THREE.Vector3()).project(camera)
      const delta = Math.hypot((point.x - pointer.x) * width / 2, (point.y - pointer.y) * height / 2)
      if (delta < distance) { distance = delta; nearest = index }
    })
    return nearest
  }
  const localPointer = (event: PointerEvent) => {
    const rect = host.getBoundingClientRect()
    pointer.x = (event.clientX - rect.left) / rect.width * 2 - 1
    pointer.y = 1 - (event.clientY - rect.top) / rect.height * 2
  }
  const move = (event: PointerEvent) => {
    localPointer(event)
    if (pointer.dragging) {
      raycaster.setFromCamera(new THREE.Vector2(pointer.x, pointer.y), camera)
      const point = raycaster.ray.intersectPlane(plane, new THREE.Vector3())
      if (point) nodes[pointer.selected].position.copy(group.worldToLocal(point))
    } else host.style.cursor = nearestNode() >= 0 ? 'grab' : 'default'
  }
  const down = (event: PointerEvent) => {
    if (event.pointerType === 'touch') return
    localPointer(event)
    const index = nearestNode()
    if (index < 0) return
    pointer.selected = index
    pointer.dragging = true
    host.dataset.dragging = 'true'
    host.style.cursor = 'grabbing'
    host.setPointerCapture(event.pointerId)
  }
  const up = () => { pointer.dragging = false; delete host.dataset.dragging; host.style.cursor = 'default' }
  const resize = () => {
    const { width, height } = host.getBoundingClientRect()
    if (!width || !height) return
    renderer.setSize(width, height, false)
    camera.aspect = width / height
    camera.updateProjectionMatrix()
  }
  const observer = new ResizeObserver(resize)
  observer.observe(host)
  resize()
  const tick = (now: number) => {
    if (!active || dead) return
    frame = requestAnimationFrame(tick)
    if (now - last < 1000 / 30) return
    const dt = Math.min((now - last) / 1000, 0.05)
    last = now; time += dt
    group.rotation.y += (pointer.x * 0.07 - group.rotation.y) * 0.04
    group.rotation.x += (-pointer.y * 0.04 - group.rotation.x) * 0.04
    nodes.forEach((node, i) => {
      if (!(pointer.dragging && pointer.selected === i)) node.position.y += Math.cos(time * 0.7 + i) * dt * 0.12
      const next = nodes[(i + 5) % nodes.length]
      links.set([node.position.x, node.position.y, node.position.z, next.position.x, next.position.y, next.position.z], i * 6)
    })
    linkGeometry.attributes.position.needsUpdate = true
    rain.forEach((sprite, i) => {
      sprite.position.y -= dt * (0.3 + i % 3 * 0.1)
      if (sprite.position.y < -6) sprite.position.y = 6
    })
    renderer.render(scene, camera)
  }
  const visibility = (event: Event) => {
    const next = (event as CustomEvent<boolean>).detail
    if (next === active) return
    active = next
    cancelAnimationFrame(frame)
    if (active) { last = performance.now(); frame = requestAnimationFrame(tick) }
  }
  element.addEventListener('network-visibility', visibility)
  host.addEventListener('pointermove', move)
  host.addEventListener('pointerdown', down)
  host.addEventListener('pointerup', up)
  host.addEventListener('pointercancel', up)
  const lost = (event: Event) => { event.preventDefault(); active = false; cancelAnimationFrame(frame) }
  renderer.domElement.addEventListener('webglcontextlost', lost)
  return () => {
    dead = true
    cancelAnimationFrame(frame)
    observer.disconnect()
    element.removeEventListener('network-visibility', visibility)
    host.removeEventListener('pointermove', move)
    host.removeEventListener('pointerdown', down)
    host.removeEventListener('pointerup', up)
    host.removeEventListener('pointercancel', up)
    nodeGeometry.dispose(); nodeMaterial.dispose(); linkGeometry.dispose(); linkMaterial.dispose()
    materials.forEach(material => material.dispose())
    textures.forEach(texture => texture.dispose())
    renderer.dispose()
    renderer.domElement.remove()
  }
}
