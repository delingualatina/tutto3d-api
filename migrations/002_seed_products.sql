-- Seed 11 initial Tutto3D products into Supabase PostgreSQL
-- Paste and Run in Supabase -> SQL Editor (idempotent / safe to re-run)

INSERT INTO products (
  id, slug, name, tagline, description,
  category, category_short, price, currency, installments_text,
  image, gallery_images, dimensions, specs, finishes,
  stock_status, stock_text, featured, rating, reviews_count
) VALUES (
  'lampara-constelacion', 'lampara-constelacion', 'Lámpara Constelación', 'Diseño paramétrico estriado con microperforaciones de luz y base trípode', 'Luminaria escultural de mesa de la Línea Lumina impresa en 3D con bio-polímeros sustentables. Su cuerpo cilíndrico de estrías fluidas incorpora delicadas microperforaciones que proyectan destellos estelares, generando una atmósfera cálida y envolvente. Incluye base trípode minimalista y foco LED cálido.',
  'Lámparas (Línea Lumina)', 'Lámpara Lumina', 44500, 'ARS', '3 cuotas sin interés o 10% OFF por transferencia',
  '/images/lampara-constelacion.jpg', '["/images/lampara-constelacion.jpg"]'::jsonb, '{"height":"24 cm","diameter":"18 cm","weight":"420 g"}'::jsonb, '{"layerResolution":"0.20mm micro-capas de alta definición","material":"Bio-PLA sustentable de origen vegetal","bulbSocket":"E27 LED Cálido 2700K (Incluido)","cableType":"Cable textil con interruptor de paso","productionTime":"16 horas de impresión aditiva continua"}'::jsonb, '[{"id":"blanco-marfil","name":"Blanco Marfil Traslúcido","hex":"#F6F3EE","description":"El acabado original de máxima difusión lumínica y destellos cálidos"},{"id":"arena","name":"Arena Cálida","hex":"#E5DFD3","description":"Textura mate mineral suave"},{"id":"terracota","name":"Terracota Silvestre","hex":"#C87D55","description":"Acento arcilla cálido que resalta la luz interior"},{"id":"basalto","name":"Basalto Grafito","hex":"#343538","description":"Acabado moderno de alto contraste"}]'::jsonb,
  'in_stock', 'En Stock (Entrega Inmediata)', TRUE, 5, 38
)
ON CONFLICT (id) DO UPDATE SET
  slug = EXCLUDED.slug,
  name = EXCLUDED.name,
  tagline = EXCLUDED.tagline,
  description = EXCLUDED.description,
  category = EXCLUDED.category,
  category_short = EXCLUDED.category_short,
  price = EXCLUDED.price,
  currency = EXCLUDED.currency,
  installments_text = EXCLUDED.installments_text,
  image = EXCLUDED.image,
  gallery_images = EXCLUDED.gallery_images,
  dimensions = EXCLUDED.dimensions,
  specs = EXCLUDED.specs,
  finishes = EXCLUDED.finishes,
  stock_status = EXCLUDED.stock_status,
  stock_text = EXCLUDED.stock_text,
  featured = EXCLUDED.featured,
  rating = EXCLUDED.rating,
  reviews_count = EXCLUDED.reviews_count;

INSERT INTO products (
  id, slug, name, tagline, description,
  category, category_short, price, currency, installments_text,
  image, gallery_images, dimensions, specs, finishes,
  stock_status, stock_text, featured, rating, reviews_count
) VALUES (
  'colgante-tessela', 'colgante-tessela', 'Colgante Tessela 3D', 'Luminaria colgante con trama micro-texturada y cuello estilizado para comedores y barras', 'Luminaria de suspensión de silueta botánica contemporánea de la Línea Lumina. Su superficie paramétrica filtra y suaviza la luz, generando una iluminación puntual cálida hacia mesas, islas de cocina y barras, con una presencia escultórica sobria tanto individual como en tríos.',
  'Lámparas (Línea Lumina)', 'Lámpara Lumina', 49500, 'ARS', '3 cuotas sin interés o 10% OFF por transferencia',
  '/images/colgante-textura-arena.jpg', '["/images/colgante-textura-arena.jpg","/images/colgante-trio-ambiente.jpg"]'::jsonb, '{"height":"28 cm","diameter":"22 cm","weight":"380 g"}'::jsonb, '{"layerResolution":"0.20mm micro-textura paramétrica","material":"Bio-PLA de origen vegetal sustentable","bulbSocket":"E27 LED Cálido 2700K (Incluido)","cableType":"Cable textil negro regulable 1.8m con florón a tono","productionTime":"18 horas de manufactura digital aditiva"}'::jsonb, '[{"id":"arena-tostada","name":"Arena Tostada / Terracota Soft","hex":"#D2A679","description":"Tono cálido orgánico con micro-trama trenzada"},{"id":"blanco-marfil","name":"Blanco Cáscara","hex":"#F6F3EE","description":"Difusión suave y acabado marfil"},{"id":"basalto","name":"Basalto Grafito","hex":"#343538","description":"Acento sobrio de alto impacto visual"}]'::jsonb,
  'in_stock', 'En Stock (Entrega Inmediata)', TRUE, 4.9, 24
)
ON CONFLICT (id) DO UPDATE SET
  slug = EXCLUDED.slug,
  name = EXCLUDED.name,
  tagline = EXCLUDED.tagline,
  description = EXCLUDED.description,
  category = EXCLUDED.category,
  category_short = EXCLUDED.category_short,
  price = EXCLUDED.price,
  currency = EXCLUDED.currency,
  installments_text = EXCLUDED.installments_text,
  image = EXCLUDED.image,
  gallery_images = EXCLUDED.gallery_images,
  dimensions = EXCLUDED.dimensions,
  specs = EXCLUDED.specs,
  finishes = EXCLUDED.finishes,
  stock_status = EXCLUDED.stock_status,
  stock_text = EXCLUDED.stock_text,
  featured = EXCLUDED.featured,
  rating = EXCLUDED.rating,
  reviews_count = EXCLUDED.reviews_count;

INSERT INTO products (
  id, slug, name, tagline, description,
  category, category_short, price, currency, installments_text,
  image, gallery_images, dimensions, specs, finishes,
  stock_status, stock_text, featured, rating, reviews_count
) VALUES (
  'lampara-vortice', 'lampara-vortice', 'Lámpara Vórtice Twist', 'Geometría helicoidal paramétrica con textura en espiral y base símil madera', 'Luminaria escultural de mesa con silueta orgánica helicoidal de la Línea Lumina. Sus ondas envolventes en espiral crean un cautivante juego de sombras y degradados lumínicos al encenderse. Montada sobre base circular cálida, ideal para mesas de noche y escritorios.',
  'Lámparas (Línea Lumina)', 'Lámpara Lumina', 46500, 'ARS', '3 cuotas sin interés o 10% OFF por transferencia',
  '/images/lampara-vortice.jpg', '["/images/lampara-vortice.jpg"]'::jsonb, '{"height":"22 cm","diameter":"16 cm","weight":"360 g"}'::jsonb, '{"layerResolution":"0.20mm micro-capas de torsión continua","material":"Bio-PLA traslúcido y base texturada madera","bulbSocket":"E27 LED Cálido 2700K (Incluido)","cableType":"Cable textil con interruptor de paso","productionTime":"15 horas de impresión aditiva de precisión"}'::jsonb, '[{"id":"blanco-marfil","name":"Blanco Marfil Traslúcido","hex":"#F6F3EE","description":"Difusión suave con textura estriada helicoidal"},{"id":"arena","name":"Arena Cálida","hex":"#E5DFD3","description":"Tono mineral suave con base cálida"},{"id":"terracota","name":"Terracota Silvestre","hex":"#C87D55","description":"Acento arcilla cálido que resalta la torsión de la forma"}]'::jsonb,
  'in_stock', 'En Stock (Entrega Inmediata)', TRUE, 5, 19
)
ON CONFLICT (id) DO UPDATE SET
  slug = EXCLUDED.slug,
  name = EXCLUDED.name,
  tagline = EXCLUDED.tagline,
  description = EXCLUDED.description,
  category = EXCLUDED.category,
  category_short = EXCLUDED.category_short,
  price = EXCLUDED.price,
  currency = EXCLUDED.currency,
  installments_text = EXCLUDED.installments_text,
  image = EXCLUDED.image,
  gallery_images = EXCLUDED.gallery_images,
  dimensions = EXCLUDED.dimensions,
  specs = EXCLUDED.specs,
  finishes = EXCLUDED.finishes,
  stock_status = EXCLUDED.stock_status,
  stock_text = EXCLUDED.stock_text,
  featured = EXCLUDED.featured,
  rating = EXCLUDED.rating,
  reviews_count = EXCLUDED.reviews_count;

INSERT INTO products (
  id, slug, name, tagline, description,
  category, category_short, price, currency, installments_text,
  image, gallery_images, dimensions, specs, finishes,
  stock_status, stock_text, featured, rating, reviews_count
) VALUES (
  'lampara-plisse', 'lampara-plisse', 'Lámpara Plissé Fluted', 'Diseño estriado vertical de alta refracción y difusión suave 360°', 'Luminaria cilíndrica de mesa de la Línea Lumina caracterizada por sus estrías verticales facetadas de inspiración nórdica y clásica. Al encenderse, la luz se filtra a través de las micro-crestas creando un suave halo envolvente y un degradé hipnótico en techos y paredes.',
  'Lámparas (Línea Lumina)', 'Lámpara Lumina', 43900, 'ARS', '3 cuotas sin interés o 10% OFF por transferencia',
  '/images/lampara-plisse-cylindro.jpg', '["/images/lampara-plisse-cylindro.jpg"]'::jsonb, '{"height":"20 cm","diameter":"14 cm","weight":"320 g"}'::jsonb, '{"layerResolution":"0.20mm micro-plisado continuo","material":"Bio-PLA traslúcido de origen vegetal","bulbSocket":"E27 LED Cálido 2700K (Incluido)","cableType":"Cable textil con interruptor de paso","productionTime":"13 horas de impresión aditiva continua"}'::jsonb, '[{"id":"blanco-marfil","name":"Blanco Marfil Traslúcido","hex":"#F6F3EE","description":"Difusión diáfana de máxima luminosidad y calidez"},{"id":"arena","name":"Arena Cálida","hex":"#E5DFD3","description":"Tono mineral mate suave"},{"id":"basalto","name":"Basalto Grafito","hex":"#343538","description":"Acento moderno contemporáneo"}]'::jsonb,
  'in_stock', 'En Stock (Entrega Inmediata)', FALSE, 4.9, 27
)
ON CONFLICT (id) DO UPDATE SET
  slug = EXCLUDED.slug,
  name = EXCLUDED.name,
  tagline = EXCLUDED.tagline,
  description = EXCLUDED.description,
  category = EXCLUDED.category,
  category_short = EXCLUDED.category_short,
  price = EXCLUDED.price,
  currency = EXCLUDED.currency,
  installments_text = EXCLUDED.installments_text,
  image = EXCLUDED.image,
  gallery_images = EXCLUDED.gallery_images,
  dimensions = EXCLUDED.dimensions,
  specs = EXCLUDED.specs,
  finishes = EXCLUDED.finishes,
  stock_status = EXCLUDED.stock_status,
  stock_text = EXCLUDED.stock_text,
  featured = EXCLUDED.featured,
  rating = EXCLUDED.rating,
  reviews_count = EXCLUDED.reviews_count;

INSERT INTO products (
  id, slug, name, tagline, description,
  category, category_short, price, currency, installments_text,
  image, gallery_images, dimensions, specs, finishes,
  stock_status, stock_text, featured, rating, reviews_count
) VALUES (
  'lampara-prisma-torsion', 'lampara-prisma-torsion', 'Lámpara Prisma Torsión', 'Silueta escultórica helicoidal de base cuadrangular sobre pedestal de madera', 'Obra de iluminación paramétrica de gran porte de la Línea Lumina que evoluciona desde una base cuadrada hasta un remate girado a 90 grados. Sus caras estriadas facetadas refractan la luz de forma asimétrica sobre un pedestal biselado de madera natural.',
  'Lámparas (Línea Lumina)', 'Lámpara Lumina', 53900, 'ARS', '3 cuotas sin interés o 10% OFF por transferencia',
  '/images/lampara-prisma-torsion.jpg', '["/images/lampara-prisma-torsion.jpg"]'::jsonb, '{"height":"34 cm","diameter":"16 cm","weight":"540 g"}'::jsonb, '{"layerResolution":"0.20mm definición paramétrica","material":"Bio-PLA traslúcido y pedestal de madera natural","bulbSocket":"E27 LED Cálido 2700K (Incluido)","cableType":"Cable textil nórdico con interruptor","productionTime":"21 horas de manufactura digital"}'::jsonb, '[{"id":"blanco-marfil","name":"Blanco Seda & Madera","hex":"#F6F3EE","description":"Acabado traslúcido sedoso sobre base cálida de madera"},{"id":"arena-tostada","name":"Arena Tostada","hex":"#D2A679","description":"Tono terroso cálido contemporáneo"},{"id":"terracota","name":"Terracota Silvestre","hex":"#C87D55","description":"Arcilla rústica que potencia la curvatura de la luz"}]'::jsonb,
  'in_stock', 'En Stock (Entrega Inmediata)', TRUE, 5, 31
)
ON CONFLICT (id) DO UPDATE SET
  slug = EXCLUDED.slug,
  name = EXCLUDED.name,
  tagline = EXCLUDED.tagline,
  description = EXCLUDED.description,
  category = EXCLUDED.category,
  category_short = EXCLUDED.category_short,
  price = EXCLUDED.price,
  currency = EXCLUDED.currency,
  installments_text = EXCLUDED.installments_text,
  image = EXCLUDED.image,
  gallery_images = EXCLUDED.gallery_images,
  dimensions = EXCLUDED.dimensions,
  specs = EXCLUDED.specs,
  finishes = EXCLUDED.finishes,
  stock_status = EXCLUDED.stock_status,
  stock_text = EXCLUDED.stock_text,
  featured = EXCLUDED.featured,
  rating = EXCLUDED.rating,
  reviews_count = EXCLUDED.reviews_count;

INSERT INTO products (
  id, slug, name, tagline, description,
  category, category_short, price, currency, installments_text,
  image, gallery_images, dimensions, specs, finishes,
  stock_status, stock_text, featured, rating, reviews_count
) VALUES (
  'violin-electrico-aura-3d', 'violin-electrico-aura-3d', 'Violín Eléctrico Paramétrico Aura 3D', 'Línea Luthier 3D: Estructura esqueletal voronoi ultraliviana con captación piezoeléctrica activa', 'Instrumento de concierto de la Línea Luthier 3D Tutto3D. Diseñado mediante simulación acústica por elementos finitos y fabricado con celosía voronoi bio-polimérica y alma de fibra de carbono. Ofrece un sustain cristalino, resonancia libre de acoples y comodidad ergonómica inigualable. Salida estándar de 1/4 y previo activo.',
  'Instrumentos (Línea Luthier 3D)', 'Luthier 3D', 185000, 'ARS', '3 cuotas sin interés o 10% OFF por transferencia',
  '/images/violin-electrico-3d.jpg', '["/images/violin-electrico-3d.jpg"]'::jsonb, '{"height":"60 cm","width":"21 cm","weight":"490 g"}'::jsonb, '{"layerResolution":"0.16mm precisión de luthería aditiva","material":"Bio-Composite reforzado con fibra de carbono y alma de grafito","pickups":"Sensor piezoeléctrico puente activo con control de volumen y tono","tuning":"Clavijero mecánico Wittner Finetune de ultra precisión","productionTime":"36 horas de impresión y calibración artesanal en taller"}'::jsonb, '[{"id":"marfil-grafito","name":"Marfil Atelier & Grafito","hex":"#F4F0EA","description":"Cuerpo esqueletal marfil mate con diapasón negro carbón"},{"id":"basalto-mate","name":"Basalto Stealth","hex":"#26262B","description":"Negro profundo mate contemporáneo"},{"id":"terracota-rustico","name":"Terracota Luthiery","hex":"#C87D55","description":"Tono cálido tradicional con textura aditiva visible"}]'::jsonb,
  'in_stock', 'En Stock (Calibrado en Taller)', TRUE, 5, 16
)
ON CONFLICT (id) DO UPDATE SET
  slug = EXCLUDED.slug,
  name = EXCLUDED.name,
  tagline = EXCLUDED.tagline,
  description = EXCLUDED.description,
  category = EXCLUDED.category,
  category_short = EXCLUDED.category_short,
  price = EXCLUDED.price,
  currency = EXCLUDED.currency,
  installments_text = EXCLUDED.installments_text,
  image = EXCLUDED.image,
  gallery_images = EXCLUDED.gallery_images,
  dimensions = EXCLUDED.dimensions,
  specs = EXCLUDED.specs,
  finishes = EXCLUDED.finishes,
  stock_status = EXCLUDED.stock_status,
  stock_text = EXCLUDED.stock_text,
  featured = EXCLUDED.featured,
  rating = EXCLUDED.rating,
  reviews_count = EXCLUDED.reviews_count;

INSERT INTO products (
  id, slug, name, tagline, description,
  category, category_short, price, currency, installments_text,
  image, gallery_images, dimensions, specs, finishes,
  stock_status, stock_text, featured, rating, reviews_count
) VALUES (
  'ukelele-honeycomb-resonator', 'ukelele-honeycomb-resonator', 'Ukelele Concierto Honeycomb 3D', 'Línea Luthier 3D: Tapa armónica en panal de abejas paramétrico para una proyección brillante', 'Ukelele tamaño concierto de la Línea Luthier 3D con cámara de resonancia optimizada computacionalmente. Su estructura de panal micro-celular permite una vibración simétrica y un timbre cálido, dulce y con gran volumen acústico natural. Puente de madera noble y clavijeros blindados.',
  'Instrumentos (Línea Luthier 3D)', 'Luthier 3D', 89000, 'ARS', '3 cuotas sin interés o 10% OFF por transferencia',
  '/images/ukelele-honeycomb-3d.jpg', '["/images/ukelele-honeycomb-3d.jpg"]'::jsonb, '{"height":"61 cm","width":"22 cm","weight":"410 g"}'::jsonb, '{"layerResolution":"0.18mm optimización de resonancia","material":"Bio-PLA acústico mineral con mástil de madera dura","tuning":"Clavijero blindado 1:18 con cuerdas Aquila Supernylgut","productionTime":"24 horas de manufactura aditiva y ajuste manual"}'::jsonb, '[{"id":"terracota-madera","name":"Terracota Acústico & Cedro","hex":"#BA6844","description":"Acabado cálido con textura de panal abierta"},{"id":"arena-tostada","name":"Arena Tostada","hex":"#D2A679","description":"Tono natural mate de alta vibración"},{"id":"blanco-marfil","name":"Blanco Cáscara","hex":"#F6F3EE","description":"Estética nórdica minimalista"}]'::jsonb,
  'in_stock', 'En Stock (Listo para Tocar)', TRUE, 4.9, 21
)
ON CONFLICT (id) DO UPDATE SET
  slug = EXCLUDED.slug,
  name = EXCLUDED.name,
  tagline = EXCLUDED.tagline,
  description = EXCLUDED.description,
  category = EXCLUDED.category,
  category_short = EXCLUDED.category_short,
  price = EXCLUDED.price,
  currency = EXCLUDED.currency,
  installments_text = EXCLUDED.installments_text,
  image = EXCLUDED.image,
  gallery_images = EXCLUDED.gallery_images,
  dimensions = EXCLUDED.dimensions,
  specs = EXCLUDED.specs,
  finishes = EXCLUDED.finishes,
  stock_status = EXCLUDED.stock_status,
  stock_text = EXCLUDED.stock_text,
  featured = EXCLUDED.featured,
  rating = EXCLUDED.rating,
  reviews_count = EXCLUDED.reviews_count;

INSERT INTO products (
  id, slug, name, tagline, description,
  category, category_short, price, currency, installments_text,
  image, gallery_images, dimensions, specs, finishes,
  stock_status, stock_text, featured, rating, reviews_count
) VALUES (
  'guitarra-silent-nexus-3d', 'guitarra-silent-nexus-3d', 'Guitarra Silent Nexus Travel 3D', 'Línea Luthier 3D: Guitarra silenciosa de marco ergonómico modular desmontable', 'Guitarra electroacústica silenciosa de viaje de la Línea Luthier 3D. Su marco exterior curvado es desmontable para transportarla cómodamente en mochila. Posee previo con salida directa para auriculares (para practicar en silencio) y conexión plug para amplificador o placa de audio de estudio.',
  'Instrumentos (Línea Luthier 3D)', 'Luthier 3D', 220000, 'ARS', '3 cuotas sin interés o 10% OFF por transferencia',
  '/images/guitarra-travel-3d.jpg', '["/images/guitarra-travel-3d.jpg"]'::jsonb, '{"height":"85 cm","width":"30 cm","weight":"1150 g"}'::jsonb, '{"layerResolution":"0.20mm micro-nervaduras de refuerzo","material":"Cuerpo central en madera estacionada con aletas impresas en 3D","pickups":"Preamp activo con EQ de 2 bandas, afinador y salida 3.5mm/6.3mm","productionTime":"40 horas de maquinado e impresión de precisión"}'::jsonb, '[{"id":"blanco-nogal","name":"Blanco Seda & Nogal","hex":"#F4F0EA","description":"Aletas marfil mate y centro de madera natural"},{"id":"basalto-grafito","name":"Basalto & Ébano","hex":"#343538","description":"Acabado mate de alto contraste para escenario"}]'::jsonb,
  'made_to_order', 'Fabricación por Pedido (7 días)', TRUE, 5, 12
)
ON CONFLICT (id) DO UPDATE SET
  slug = EXCLUDED.slug,
  name = EXCLUDED.name,
  tagline = EXCLUDED.tagline,
  description = EXCLUDED.description,
  category = EXCLUDED.category,
  category_short = EXCLUDED.category_short,
  price = EXCLUDED.price,
  currency = EXCLUDED.currency,
  installments_text = EXCLUDED.installments_text,
  image = EXCLUDED.image,
  gallery_images = EXCLUDED.gallery_images,
  dimensions = EXCLUDED.dimensions,
  specs = EXCLUDED.specs,
  finishes = EXCLUDED.finishes,
  stock_status = EXCLUDED.stock_status,
  stock_text = EXCLUDED.stock_text,
  featured = EXCLUDED.featured,
  rating = EXCLUDED.rating,
  reviews_count = EXCLUDED.reviews_count;

INSERT INTO products (
  id, slug, name, tagline, description,
  category, category_short, price, currency, installments_text,
  image, gallery_images, dimensions, specs, finishes,
  stock_status, stock_text, featured, rating, reviews_count
) VALUES (
  'kokedama-flotante-levita', 'kokedama-flotante-levita', 'Kokedama Flotante Levita Natura 3D', 'DecoVerde 3D: Cuna geométrica de levitación magnética con esfera vegetal viva', 'Pieza emblemática de la línea DecoVerde 3D (Natura, Kokedamas y 3D) de Tutto3D. Una cuna paramétrica impresa en bio-polímero mineral que sostiene y hace levitar en el aire una auténtica bola de kokedama con musgo vivo y helecho o ficus micro. Rotación suave y efecto zen hipnótico.',
  'DecoVerde 3D (Natura, Kokedamas y 3D)', 'DecoVerde 3D', 68000, 'ARS', '3 cuotas sin interés o 10% OFF por transferencia',
  '/images/kokedama-flotante-3d.jpg', '["/images/kokedama-flotante-3d.jpg"]'::jsonb, '{"height":"25 cm","diameter":"16 cm","weight":"850 g"}'::jsonb, '{"layerResolution":"0.16mm estriado de alta fidelidad","material":"Bio-PLA mineral blanco arena y base electromagnética de bajo consumo","irrigation":"Esfera kokedama de musgo vivo por inmersión semanal","productionTime":"19 horas de impresión aditiva continua"}'::jsonb, '[{"id":"arena-mineral","name":"Arena Mineral & Blanco","hex":"#E5DFD3","description":"Textura pétrea suave que realza el verde vivo"},{"id":"terracota-soft","name":"Terracota Soft","hex":"#C87D55","description":"Tono tierra cocida artesanal"},{"id":"basalto-zen","name":"Basalto Zen","hex":"#343538","description":"Piedra negra volcánica para contraste vegetal"}]'::jsonb,
  'in_stock', 'En Stock (Incluye Kokedama Viva)', TRUE, 5, 42
)
ON CONFLICT (id) DO UPDATE SET
  slug = EXCLUDED.slug,
  name = EXCLUDED.name,
  tagline = EXCLUDED.tagline,
  description = EXCLUDED.description,
  category = EXCLUDED.category,
  category_short = EXCLUDED.category_short,
  price = EXCLUDED.price,
  currency = EXCLUDED.currency,
  installments_text = EXCLUDED.installments_text,
  image = EXCLUDED.image,
  gallery_images = EXCLUDED.gallery_images,
  dimensions = EXCLUDED.dimensions,
  specs = EXCLUDED.specs,
  finishes = EXCLUDED.finishes,
  stock_status = EXCLUDED.stock_status,
  stock_text = EXCLUDED.stock_text,
  featured = EXCLUDED.featured,
  rating = EXCLUDED.rating,
  reviews_count = EXCLUDED.reviews_count;

INSERT INTO products (
  id, slug, name, tagline, description,
  category, category_short, price, currency, installments_text,
  image, gallery_images, dimensions, specs, finishes,
  stock_status, stock_text, featured, rating, reviews_count
) VALUES (
  'maceta-autorriego-oasis-voronoi', 'maceta-autorriego-oasis-voronoi', 'Maceta Autorriego Biomimética Oasis 3D', 'DecoVerde 3D: Sistema capilar pasivo con malla celular exterior y depósito oculto', 'Maceta de diseño celular orgánico de la línea DecoVerde 3D. Cuenta con un reservorio inferior inteligente que abastece de humedad a las raíces de forma autónoma durante hasta 3 semanas mediante mecha capilar de algodón bio. El visor inferior indica cuándo recargar agua.',
  'DecoVerde 3D (Natura, Kokedamas y 3D)', 'DecoVerde 3D', 32500, 'ARS', '3 cuotas sin interés o 10% OFF por transferencia',
  '/images/maceta-autorriego-3d.jpg', '["/images/maceta-autorriego-3d.jpg"]'::jsonb, '{"height":"17 cm","diameter":"15 cm","weight":"290 g"}'::jsonb, '{"layerResolution":"0.20mm celosía voronoi orgánica","material":"Bio-PLA impermeable de alta densidad con pigmentos minerales","irrigation":"Depósito de 350ml con mecha capilar autorregulable","productionTime":"12 horas de manufactura aditiva"}'::jsonb, '[{"id":"arena-terracota","name":"Arena Cálida & Terracota","hex":"#D2A679","description":"Bicolor con celosía exterior arena y base terracota"},{"id":"blanco-marfil","name":"Blanco Marfil Monocromo","hex":"#F6F3EE","description":"Diseño puro y luminoso"},{"id":"verde-oliva","name":"Oliva Botánico & Arena","hex":"#606C38","description":"Acento natural y botánico"}]'::jsonb,
  'in_stock', 'En Stock (Entrega Inmediata)', TRUE, 4.9, 29
)
ON CONFLICT (id) DO UPDATE SET
  slug = EXCLUDED.slug,
  name = EXCLUDED.name,
  tagline = EXCLUDED.tagline,
  description = EXCLUDED.description,
  category = EXCLUDED.category,
  category_short = EXCLUDED.category_short,
  price = EXCLUDED.price,
  currency = EXCLUDED.currency,
  installments_text = EXCLUDED.installments_text,
  image = EXCLUDED.image,
  gallery_images = EXCLUDED.gallery_images,
  dimensions = EXCLUDED.dimensions,
  specs = EXCLUDED.specs,
  finishes = EXCLUDED.finishes,
  stock_status = EXCLUDED.stock_status,
  stock_text = EXCLUDED.stock_text,
  featured = EXCLUDED.featured,
  rating = EXCLUDED.rating,
  reviews_count = EXCLUDED.reviews_count;

INSERT INTO products (
  id, slug, name, tagline, description,
  category, category_short, price, currency, installments_text,
  image, gallery_images, dimensions, specs, finishes,
  stock_status, stock_text, featured, rating, reviews_count
) VALUES (
  'jardin-vertical-hexaflora', 'jardin-vertical-hexaflora', 'Cuadro Jardín Vertical HexaFlora 3D', 'DecoVerde 3D: Módulo mural hexagonal paramétrico con musgo nórdico y suculentas', 'Cuadro botánico tridimensional para pared de la línea DecoVerde 3D. Módulo hexagonal entrelazable con celdas profundas para musgo nórdico preservado y plantas crasas vivas. Crea composiciones vivas y escultóricas en living, oficinas y recepciones sin mantenimiento.',
  'DecoVerde 3D (Natura, Kokedamas y 3D)', 'DecoVerde 3D', 54000, 'ARS', '3 cuotas sin interés o 10% OFF por transferencia',
  '/images/jardin-vertical-3d.jpg', '["/images/jardin-vertical-3d.jpg"]'::jsonb, '{"height":"38 cm","width":"35 cm","weight":"680 g"}'::jsonb, '{"layerResolution":"0.20mm panal hexagonal reforzado","material":"Bio-PLA texturado símil madera clara con anclajes ocultos","irrigation":"Musgo preservado cero mantenimiento + celdas para suculentas","productionTime":"22 horas de manufactura digital"}'::jsonb, '[{"id":"madera-clara","name":"Símil Madera Clara & Musgo","hex":"#E5DFD3","description":"Acabado cálido y natural con musgo verde bosque"},{"id":"blanco-seda","name":"Blanco Seda Escultural","hex":"#F6F3EE","description":"Marco blanco brillante de alto contraste vegetal"},{"id":"basalto-grafito","name":"Basalto Industrial","hex":"#343538","description":"Estilo moderno nórdico e industrial"}]'::jsonb,
  'in_stock', 'En Stock (Entrega Inmediata)', TRUE, 5, 25
)
ON CONFLICT (id) DO UPDATE SET
  slug = EXCLUDED.slug,
  name = EXCLUDED.name,
  tagline = EXCLUDED.tagline,
  description = EXCLUDED.description,
  category = EXCLUDED.category,
  category_short = EXCLUDED.category_short,
  price = EXCLUDED.price,
  currency = EXCLUDED.currency,
  installments_text = EXCLUDED.installments_text,
  image = EXCLUDED.image,
  gallery_images = EXCLUDED.gallery_images,
  dimensions = EXCLUDED.dimensions,
  specs = EXCLUDED.specs,
  finishes = EXCLUDED.finishes,
  stock_status = EXCLUDED.stock_status,
  stock_text = EXCLUDED.stock_text,
  featured = EXCLUDED.featured,
  rating = EXCLUDED.rating,
  reviews_count = EXCLUDED.reviews_count;
