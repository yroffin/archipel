package domaine

// Tirer donne un nombre de 0 inclus à 1 exclu, et l'état à garder pour le tirage suivant. Le hasard fait partie du
// monde : la même graine et les mêmes ordres donnent la même partie. La méthode est SplitMix64.
func Tirer(etat uint64) (valeur float64, suivant uint64) {
	suivant = etat + 0x9e3779b97f4a7c15
	z := suivant
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	z ^= z >> 31
	return float64(z>>11) / (1 << 53), suivant
}
