---
title: 概要
---

- $\mathrm{MA}(\kappa)$ は、各 ccc ポーズセットと最大 $\kappa$ の密なセットに対して、それらすべてを満たすフィルター (@def:itma-ma) を提供します。 $\kappa = \aleph_0$ の場合は true、$\kappa = 2^{\aleph_0}$ (@prop:itma-bounds) の場合は false です。最大 $\kappa$ (@lem:itma-small) のサイズのポーズで十分です。
- $\mathrm{MA}(\kappa)$ では、$\kappa$ ヌル セットの和集合はヌル (@thm:itma-null)、$\kappa$ 貧弱セットの和集合は貧弱 (@thm:itma-meager) になります。
- $\mathrm{MA}(\aleph_1)$ の下には Suslin ライン (@thm:itma-suslin) はなく、2 つの ccc ポーズセットの積には ccc (@thm:itma-product) があります。
- $\mathrm{MA}(\kappa)$ の下では、$\omega$ の 1 つのサブセットが、サイズ $\kappa$ のほぼ互いに素なファミリーのサブセットをコード化します。したがって、$2^\kappa = 2^{\aleph_0}$ (@thm:itma-almost-disjoint)、MA では連続体は通常 (@cor:itma-regular) になります。
- $\mathbb{P} * \dot{\mathbb{Q}}$(@thm:itma-two-step)で強制法2段が1段になります。両方のステップの ccc は ccc (@thm:itma-ccc-two-step) になります。
- 有限サポート反復では ccc (@thm:itma-ccc-iteration) が維持されます。長さが規則的で数えられない場合、最後のステップ (@lem:itma-reals-last-stage) の前に小さなセットが表示されます。
- 簿記 (@lem:itma-bookkeeping、@alg:itma-bookkeeping) を使用すると、反復により $2^{\aleph_0} = \kappa$ (@thm:itma-solovay-tennenbaum) を含む MA のモデルが得られます。したがって、ZFC は、一貫性があれば、Suslin の仮説 (@cor:itma-suslin-independent) を決定しません。
- $\aleph_1 \le \mathfrak{p} \le \mathfrak{t} \le \mathfrak{b} \le \mathfrak{d} \le 2^{\aleph_0}$ (@thm:itma-inequalities)、MA では最後の 4 つの記号は等号 (@prop:itma-ma-characteristics) です。
- PFA と MM は、より多くのポーズセットのフィルターを要求します (@def:itma-pfa)。どちらも $2^{\aleph_0} = \aleph_2$ を意味します。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\mathrm{MA}(\kappa)$、$\mathrm{MA}$ | $\kappa$ 密集合とすべての $\kappa < 2^{\aleph_0}$ に対する Martin の公理 | |
| $\mathbb{A}_\varepsilon$ | $\varepsilon$ 未満の開いたメジャーセットのポセット | |
| $\mathbb{P}_T$ | $T$ の木を逆さまにして、ポーズとして | |
| $A_x$ | $x \in 2^\omega$ が作成する二分木の枝 | |
| $\dot{\mathbb{Q}}$ |ポセットの名前 | @sec:itma-two-step |
| $\mathbb{P} * \dot{\mathbb{Q}}$ | 2 段階の反復 | @sec:itma-two-step |
| $G * H$ | 2 つのステップ $G$ および $H$ の汎用フィルター | |
| $\operatorname{supp}(p)$ |条件 $p$ のサポート | |
| $i_{\beta\alpha}$ | $\mathbb{P}_\beta$ の $\mathbb{P}_\alpha$ への埋め込み | |
| $G_\beta$ | $G$ の最初の $\beta$ ステップへの制限 | |
| $f \le^* g$、$A \subseteq^* B$ |有限数の例外までは true | |
| $\mathfrak{p}$、$\mathfrak{t}$ |擬似交差点番号とタワー番号 | |
| $\mathfrak{b}$、$\mathfrak{d}$ |境界数と支配数 | |
