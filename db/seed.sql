INSERT INTO policies (id, region, data_category, purpose, effect, priority) VALUES
  ('analytics-ok',          '*',  '*',        'analytics',        'allow',           1),
  ('support-email-ok',      '*',  'email',    'customer_support', 'allow',           1),
  ('eu-ads-need-consent',   'EU', '*',        'advertising',      'require_consent', 10),
  ('ca-sale-needs-consent', 'CA', '*',        'data_sale',        'require_consent', 10),
  ('no-health-ads',         '*',  'health',   'advertising',      'deny',            100),
  ('no-location-ads',       '*',  'location', 'advertising',      'deny',            100)
ON CONFLICT (id) DO NOTHING;

