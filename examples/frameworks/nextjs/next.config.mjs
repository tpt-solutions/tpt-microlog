/** @type {import('next').NextConfig} */
const nextConfig = {
  // Load the WASM package from node_modules at runtime instead of bundling it.
  serverExternalPackages: ['tpt-microlog'],
};

export default nextConfig;
