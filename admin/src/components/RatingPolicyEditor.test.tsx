import {it,expect} from 'vitest';
import {renderToStaticMarkup} from 'react-dom/server';
import {RatingPolicyEditor} from './RatingPolicyEditor';
it('requires an explicit policy load and explains foreign review',()=>{
 const html=renderToStaticMarkup(<RatingPolicyEditor session={{token:'test',username:'editor',role:'SUPER_ADMIN'}}/>);
 expect(html).toContain('Cargar política activa');expect(html).toContain('siempre requieren confirmación individual');expect(html).not.toContain('Activar nueva versión');
});
