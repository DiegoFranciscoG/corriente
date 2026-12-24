import { useState } from 'react'
import { calendario, suscribir, suscribirGoogle } from '../logica/compartir'
import type { Canton } from '../tipos'

/** Seguir un cantón sin dar el correo ni instalar nada: un calendario que cambia solo. */
export function Seguir({ canton, callada }: { canton: Canton; callada?: string }) {
  const [copiado, setCopiado] = useState(false)
  return (
    <section className="seguir" aria-labelledby="seguir-titulo">
      <h2 id="seguir-titulo">Que te avise tu calendario</h2>
      <p>
        Suscríbete una vez y los cortes de {canton.nombre} aparecen solos en tu teléfono, con alarma a las
        20:00 de la noche anterior. Si la empresa retira un corte, el calendario lo marca como cancelado.
      </p>
      {callada && (
        <p>
          <strong>Hoy llegaría vacío:</strong> {callada} no avisa en su página. Si empieza a publicar cortes,
          se llenará solo.
        </p>
      )}
      <div className="seguir-botones">
        <a className="boton" href={suscribir(canton.dpa)}>
          iPhone, Mac u Outlook
        </a>
        <a className="boton" href={suscribirGoogle(canton.dpa)} target="_blank" rel="noreferrer">
          Google Calendar
        </a>
        <button
          type="button"
          className="boton boton-claro"
          onClick={() =>
            void navigator.clipboard.writeText(calendario(canton.dpa)).then(
              () => setCopiado(true),
              () => setCopiado(false),
            )
          }
        >
          {copiado ? 'Dirección copiada' : 'Copiar la dirección'}
        </button>
      </div>
      <p className="letra-chica">
        En Android, abre el botón de Google una vez desde una computadora: la aplicación del teléfono no deja
        suscribirse. Google puede tardar un día en traer un cambio y no usa estas alarmas. Para un corte de
        mañana, confía en esta página.
      </p>
    </section>
  )
}
