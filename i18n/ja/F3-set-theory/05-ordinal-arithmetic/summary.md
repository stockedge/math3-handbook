---
title: 概要
---

- 順順序数の和、積、べき乗は、極限 (@def:oar-addition、@def:oar-multiplication、@def:oar-exponentiation) での最高値を伴う、右側の引数の超有限再帰から得られます。
- 注文タイプとして、$\alpha + \beta$ は $\alpha$ に続く $\beta$ (@prop:oar-add-type)、$\alpha \cdot \beta$ は $\alpha$ の $\beta$ 個の連続したコピー (@prop:oar-mul-type)、$\alpha^\beta$ は有限サポートの関数 $\beta \to \alpha$ のセット (@prop:oar-finite-support) です。
- 加算と乗算は結合的であり、右側の引数では厳密に増加および連続的であり、左側の引数ではキャンセルされます。 $1 + \omega = \omega \ne \omega + 1$ と $2 \cdot \omega = \omega \ne \omega \cdot 2$ は可換ではありません。乗算は、右側ではなく左側で加算に分配されます (@prop:oar-add-laws、@prop:oar-mul-laws)。電力は $\alpha^{\beta + \gamma} = \alpha^\beta \cdot \alpha^\gamma$ および $(\alpha^\beta)^\gamma = \alpha^{\beta \cdot \gamma}$ (@prop:oar-exp-laws)、および $2^\omega = \omega$ を満たします。
- 順順序数は左側で減算し、剰余で割ることができます: $\alpha = \beta \cdot q + r$ と $r < \beta$、一方向のみ (@thm:oar-division)。
- 各順序数 $\alpha > 0$ は、一方向のみ (@thm:oar-cantor-normal-form) で、$\beta_1 > \dots > \beta_k$ および自然数 $c_i > 0$ を伴う $\omega^{\beta_1} \cdot c_1 + \dots + \omega^{\beta_k} \cdot c_k$ です。各拠点$b \ge 2$でも同様です。
- 標準形式を用語ごとに比較します (@prop:oar-normal-compare、@alg:oar-compare)。合計すると、左側の小さい項が吸収されます (@lem:oar-absorb、@alg:oar-add)。積は、左の因子 (@lem:oar-normal-arith、@alg:oar-mul) の先頭項から得られます。
- 最小のイプシロン数、$\omega^\varepsilon = \varepsilon$ を伴う最小の $\varepsilon$ は、$\varepsilon_0 = \sup \{\omega, \omega^\omega, \omega^{\omega^\omega}, \dots\}$ (@def:oar-epsilon-number、@prop:oar-epsilon-zero) です。 $\varepsilon_0$ より下の順序数は正規形の有限ツリーです。
- 各グッドスタイン配列は $0$ に達します。これは、その項の順序数を遺伝表記で読み取ると、$\varepsilon_0$ (@thm:oar-goodstein) を下回るからです。ペアノ算術ではこれを証明できません。
- Mathlib では、`Ordinal.one_add_omega0`、`Ordinal.mul_omega0`、`Ordinal.opow_add_one`、`Ordinal.opow_limit`、`Ordinal.div_add_mod`、`Ordinal.CNF` がこの章の事実を述べています。グッドスタインの定理は Mathlib にはありません。
