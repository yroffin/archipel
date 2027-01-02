import { BufferAttribute, type BufferGeometry, DoubleSide, InstancedMesh, Matrix4, Mesh, MeshLambertMaterial, type Object3D } from 'three'
import { mergeGeometries } from 'three/addons/utils/BufferGeometryUtils.js'

/** Les matières de ce qui est fondu : la couleur est dans la forme. */
export const PEINTE = new MeshLambertMaterial({ vertexColors: true, side: DoubleSide })
/** Pour ce qui a du verre. Une seule passe suffit : `fondre` met le verre après ce qu'il laisse voir. */
export const VITREE = new MeshLambertMaterial({ vertexColors: true, side: DoubleSide, transparent: true, forceSinglePass: true })

/**
 * Réunit toutes les pièces d'un objet en une seule forme : un dessin au lieu de dix. Chaque point garde la couleur de sa pièce, et
 * son opacité. Ne libère rien : les pièces sont à celui qui les a faites.
 */
export function fondre(objet: Object3D): BufferGeometry {
  objet.updateWorldMatrix(false, true)
  const pleines: BufferGeometry[] = [], vitres: BufferGeometry[] = [], place = new Matrix4()
  objet.traverse((piece) => {
    if (!(piece instanceof Mesh)) return
    const matiere = piece.material as MeshLambertMaterial
    for (let i = 0, n = piece instanceof InstancedMesh ? piece.count : 1; i < n; i++) {
      if (piece instanceof InstancedMesh) piece.getMatrixAt(i, place)
      else place.identity()
      ;(matiere.transparent ? vitres : pleines).push(peindre(piece.geometry as BufferGeometry, place.premultiply(piece.matrixWorld), matiere))
    }
  })
  const fondue = mergeGeometries([...pleines, ...vitres])
  fondue.userData.verre = vitres.length > 0
  return fondue
}

/** Une copie de la forme, à sa place et dans sa couleur, qui se fond avec n'importe quelle autre. */
function peindre(forme: BufferGeometry, place: Matrix4, { color, opacity, flatShading }: MeshLambertMaterial): BufferGeometry {
  const copie = flatShading && forme.index ? forme.toNonIndexed() : forme.clone()
  if (flatShading) copie.computeVertexNormals()
  for (const nom of Object.keys(copie.attributes)) if (nom !== 'position' && nom !== 'normal') copie.deleteAttribute(nom)
  const points = copie.attributes.position!.count, teintes = new Float32Array(points * 4)
  for (let i = 0; i < teintes.length; i += 4) {
    teintes[i] = color.r
    teintes[i + 1] = color.g
    teintes[i + 2] = color.b
    teintes[i + 3] = opacity
  }
  copie.setAttribute('color', new BufferAttribute(teintes, 4))
  if (!copie.index) copie.setIndex(Array.from({ length: points }, (_, i) => i))
  copie.clearGroups()
  return copie.applyMatrix4(place)
}
