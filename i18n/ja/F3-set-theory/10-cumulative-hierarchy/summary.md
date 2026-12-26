---
title: 概要
---

- ステージは$V_0 = \emptyset$、$V_{\alpha + 1} = \mathcal{P}(V_\alpha)$、$V_\lambda = \bigcup_{\alpha < \lambda} V_\alpha$(@def:cum-stage)です。各ステージは推移的であり、ステージは成長します (@prop:cum-stage-transitive)。有限ステージには $0, 1, 2, 4, 16, 65536$ メンバーがあり、$V_\omega$ は遺伝的に有限な集合 (@prop:cum-stage-sizes) の可算集合です。
- 推移閉包 $\operatorname{TC}(x)$ は、$x$ (@def:cum-transitive-closure) を含む最小推移セットです。これにより、財団は各セットを何らかの段階 (@thm:cum-foundation-hierarchy) に配置します。
- $x$のランクは$x \subseteq V_\alpha$(@def:cum-rank)で最低の$\alpha$です。メンバーのランクはさらに小さく、$\operatorname{rank}(x) = \sup\{\operatorname{rank}(y) + 1 : y \in x\}$ および $\operatorname{rank}(\alpha) = \alpha$ (@prop:cum-rank-properties) です。
- 財団は $\in$ 誘導 (@thm:cum-epsilon-induction) と $\in$ 再帰を与えます。ランクと推移閉包は $\in$ 再帰です。
- 日常の数学の対象は、$\omega \in V_{\omega + 1}$ と $\mathbb{R} \in V_{\omega + 6}$ です。制限値 $\lambda > \omega$ の場合、$V_\lambda$ は置き換えなしの ZFC のモデルであり、$V_{\omega + \omega}$ は置き換えに失敗します (@prop:cum-zermelo-model)。
- アクセスできない基数は、数えられない通常の強い制限 (@def:cum-inaccessible) です。 $\kappa$ にアクセスできない場合、$V_\kappa$ は ZFC (@thm:cum-inaccessible-model) のモデルであるため、ZFC が一貫していれば、ZFC は $\kappa$ が存在することを証明しません。
- 数式の各有限リストは、任意の大きさの $\alpha$ (@def:cum-reflects、@thm:cum-reflection) を含むステージ $V_\alpha$ によって反映されます。したがって、ZFC が一貫している場合 (@cor:cum-not-finite)、公理の有限セットはありません。
- `examples/F3/hfset` のプログラムは、コード化セット (@alg:cum-stage、@alg:cum-rank、@alg:cum-transitive-closure) のステージ、ランク、および推移閉包を計算します。
