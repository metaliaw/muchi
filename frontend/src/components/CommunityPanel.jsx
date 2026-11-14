import Scope from './Scope.jsx'
import { useWords } from '../useWords.jsx'
import '../styles/CommunityPanel.css'

// Quienes escriben MUCHI. Las Redes de MUCHI viven en el Pie; estas son Personas.
const AUTHORS = [
  // Firma con el nombre de su perfil; la dirección lleva el de la cuenta.
  { name: 'Murky', url: 'https://github.com/metaliaw' },
  { name: 'cangrejometralleta', url: 'https://github.com/cangrejometralleta' },
]

// MUCHI comenta su propia Licencia cuando alguien Toca algo del Aviso, y al
// Acercarse. El Acercamiento habla una vez: `mouseenter` va en el Aviso entero.
export default function CommunityPanel({ repositoryUrl = '', onLibre, onClose }) {
  const { t } = useWords()
  const sayLibre = () => onLibre?.()
  return (
    <Scope name="CommunityPanel">
      <aside className="mu-panel mu-comunidad" onMouseEnter={sayLibre}>
        {/* La X Cierra el Aviso y no lo Contesta: por eso Vive fuera de lo que hace hablar a MUCHI. */}
        <button className="mu-comunidad__cerrar" type="button" onClick={onClose}
                aria-label={t('community.close')}>×</button>
        <p className="mu-comunidad__eyebrow" onClick={sayLibre}>{t('community.eyebrow')}</p>
        <h2 onClick={sayLibre}>{t('community.title')}</h2>
        <p onClick={sayLibre}>{t('community.lives.before')}{' '}
          <a className="mu-comunidad__repositorio" href={repositoryUrl}
             target="_blank" rel="noopener noreferrer">{t('community.lives.link')}</a>.
          {' '}{t('community.lives.after')}</p>
        <nav aria-label={t('community.nav')} className="mu-comunidad__enlaces" onClick={sayLibre}>
          {repositoryUrl && (
            <a href={`${repositoryUrl}/issues/new`} target="_blank" rel="noopener noreferrer">{t('community.comment')}</a>
          )}
        </nav>
        <p className="mu-comunidad__firma" onClick={sayLibre}>
          {t('community.authors')}{' '}
          {AUTHORS.map((author) => (
            <a key={author.name} href={author.url} target="_blank" rel="noopener noreferrer">{author.name}</a>
          ))}
        </p>
      </aside>
    </Scope>
  )
}
