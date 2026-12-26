---
title: 閉じた分散ポセット
---

連鎖状態はある時点から枢機卿を保護します。これで、ある程度までは枢機卿を守ることができた。

::: definition def:pcar-closed (閉じたポーズセット)
$\kappa$ を無限基数とします。 $\mathbb{P}$ の各順序数 $\beta < \kappa$ と各減少シーケンス $(p_\xi)_{\xi < \beta}$ に対して、すべての $\xi < \beta$ に対して $q \le p_\xi$ をもつ $q \in \mathbb{P}$ が存在する場合、強制法ポーズセット $\mathbb{P}$ は **κ 閉 ** です。 (減少とは、$\xi < \eta$ の $p_\eta \le p_\xi$ を意味します。) $\omega_1$ で閉じたポーズセットは、*$\sigma$ で閉じた*とも呼ばれます。
:::

各ポセットは $\omega$ で閉じられています。 $\sigma$ で閉じたポセットでは、各減少シーケンス $p_0 \ge p_1 \ge \dots$ には下限があります。 @fig:pcar-closed は、より長いシーケンスがどのように構築されるかを示しています。各制限ステップで下限が取られます。

::: lemma lem:pcar-fn-closed (部分的な機能)
$\kappa$ が通常の無限基数の場合、$\operatorname{Fn}(I, J, \kappa)$ は $\kappa$ 閉です。
:::

::: proof
$(p_\xi)_{\xi < \beta}$ を $\beta < \kappa$ と減少させ、$q = \bigcup_{\xi < \beta} p_\xi$ とします。任意の 2 つの $p_\xi$ は 1 つの関数の一部であるため、$q$ は関数です。これは、サイズが $\kappa$ 未満の $\kappa$ 未満のセットの結合です。 $\kappa$がレギュラーなので$|q| < \kappa$。
:::

::: figure fig:pcar-closed {fig=f9-pcar-closed width=0.92}
左から右に描かれた、$\sigma$ で閉じたポーズセットの減少シーケンス。条件 $p_{n + 1}$ は、関数 $\dot{f}$ のもう 1 つの値を決定します。下限 $p_\omega$ はすべての値 $\dot{f}(0), \dot{f}(1), \dots$ を同時に決定し、シーケンスはその下に進みます。
:::

## 新機能

小さな順序数に対する新しい関数が出現しないようにするには、ポセットは何を満たさなければなりませんか?名前 $\dot{f}$ の場合、$\dot{f}(\xi)$ を決定する条件は、開密集合 $D_\xi$ を形成します。すべての値を決定する条件は、各 $D_\xi$ のメンバーです。したがって、多くの開いた密集合の共通メンバーが必要です。

::: definition def:pcar-distributive (分配ポセット)
$\kappa$ を無限基数とします。強制法ポーズセット $\mathbb{P}$ は、$\beta < \kappa$ を含む開いた密集合の各族 $(D_\xi)_{\xi < \beta}$ に対して交差 $\bigcap_{\xi < \beta} D_\xi$ が密である場合、**κ 分布** です。
:::

交差点も開いています。すべての書籍が同じ方法で数えられるわけではありません。一部の書籍では $\kappa$ の多くのセットに名前が使用されていますが、当社では $\kappa$ 未満のセットにその名前を使用しています。

::: proposition prop:pcar-distributive (閉鎖的、分散型、新しい機能なし)
$\kappa$ を $M$ の無限基数とし、$\mathbb{P} \in M$ を強制法ポセットとします。

1. $\mathbb{P}$ が $M$ で $\kappa$-closed である場合、$M$ では $\kappa$-distributive です。
2. $\mathbb{P}$ を $M$ の $\kappa$ 分散とし、$G$ を $M$ 上の $\mathbb{P}$ 上で汎用とし、$\beta < \kappa$ と $B \in M$ とします。すると、$M[G]$ の各関数 $f: \beta \to B$ は $M$ になります。
3. $\mathbb{P}$ が分離的であり、パート 2 の結論がすべての $G$、$\beta < \kappa$、および $B$ に当てはまる場合、$\mathbb{P}$ は $M$ 内で $\kappa$ 分散的になります。
:::

::: proof
*パート 1.* 私たちは $M$ で働いています。 $(D_\xi)_{\xi < \beta}$ を $\beta < \kappa$ との開いた密集合とし、$p \in \mathbb{P}$ とします。選択関数を使用した再帰により、減少シーケンス $(p_\xi)_{\xi \le \beta}$ を構築します。 $p_0 = p$ とし、$p_{\xi + 1} \le p_\xi$ を $D_\xi$ の要素とします。 $\xi \le \beta$ が極限順順序数の場合、シーケンス $(p_\eta)_{\eta < \xi}$ の長さは $\xi < \kappa$ となり、$p_\xi$ をその下限とします。次に、$\xi < \beta$ ごとに $p_\beta \le p_{\xi + 1} \in D_\xi$ になります。 $D_\xi$が開いているので、$p_\beta \in D_\xi$。つまり、$p_\beta \le p$は交差点にあります。

*パート 2.* $\dot{f}$ を $f$ の名前にし、$p \in G$ で $\dot{f}$ が $\check{\beta}$ から $\check{B}$ までの関数であることを強制法します。 $\xi < \beta$ の場合、$D_\xi$ を $q \in \mathbb{P}$ のセット ($q \perp p$、または $b \in B$ の場合は $q \le p$ と $q \Vdash \dot{f}(\check{\xi}) = \check{b}$) とします。 @thm:fnam-definability により、シーケンス $(D_\xi)_{\xi < \beta}$ は $M$ にあります。各$D_\xi$は開いています。それは密です: $r \in \mathbb{P}$ にしましょう。 $r \perp p$の場合は$r \in D_\xi$。そうでない場合は、$r$ と $p$ の共通の拡張を取り、値を決定する条件まで @lem:fnam-decide で拡張します。

したがって、$D = \bigcap_{\xi < \beta} D_\xi$ は密であり、$q \in G \cap D$ があります。 $q$ と $p$ は両方とも $G$ に含まれているため、互換性があります。したがって、$q$ は $\dot{f}$ のすべての値を決定します。各 $\xi < \beta$ の値 $f(\xi)$ は、$q \Vdash \dot{f}(\check{\xi}) = \check{b}$ を持つ一意の $b \in B$ です。これにより、$M$ で $f$ が定義されます。

*パート 3.* $(D_\xi)_{\xi < \beta} \in M$ を $\beta < \kappa$ との開いた密集合とし、$p \in \mathbb{P}$ とします。 @lem:fpos-maximal-antichain により、$M$ で各 $\xi$ の最大アンチチェーン $A_\xi \subseteq D_\xi$ を選択します。 $G$ を $p \in G$ と総称します。各 $\xi$ に対して、セット $G \cap A_\xi$ には要素 $f(\xi)$ が 1 つだけあります。関数 $f: \beta \to \mathbb{P}$ は $M[G]$ にあるため、$M$ にあります。一部の $r \in G$ と $r \le p$ では、すべての $\xi < \beta$ に対して $\check{f}(\check{\xi}) \in \dot{G}$ が強制法されます。したがって、$r$ の各拡張機能は $f(\xi)$ と互換性があります。 $\mathbb{P}$は別なので$r \le f(\xi) \in D_\xi$。したがって、$\xi < \beta$、および $r \le p$ ごとに $r \in D_\xi$ になります。
:::

したがって、分離ポーズセットの場合、「$\kappa$-distributive」と「$\kappa$ 以下の順序数には新しい関数はありません」は同じです。 「分離」がなければ、これは失敗する可能性があります。 $\mathbb{P} = \{q_0, q_1, q_2, \dots\}$を$q_0 > q_1 > q_2 > \dots$にしましょう。このポセットは何も追加しませんが、開いた密集合 $D_n = \{q_m : m \ge n\}$ には空の交差があります。

::: theorem thm:pcar-closed (閉じたポセットはκまでの基数を保存します)
$\kappa$ を $M$ の無限基数とし、$\mathbb{P} \in M$ を $M$ で $\kappa$ で閉じたものとし、$G$ を $M$ 上の $\mathbb{P}$ 上のジェネリックとする。

1. $\beta < \kappa$ が順序数の場合、$B \in M$、$f \in M[G]$ が $\beta$ から $B$、その後 $f \in M$ までの関数です。
2. $M$ の各基数 $\mu < \kappa$ について、モデル $M$ および $M[G]$ は、$\mu$ の同じサブセットを持ちます。
3. 順序数 $\mu \le \kappa$ は、$M$ の基数である場合に限り、$M[G]$ の基数になります。
4. $\lambda \in M$ が $\operatorname{cf}^M(\lambda) \le \kappa$ の極限順序の場合、$\operatorname{cf}^{M[G]}(\lambda) = \operatorname{cf}^M(\lambda)$。

これはすべて、$M$ で $\kappa$ 分布である各ポーズセットに当てはまります。
:::

::: proof
*パート 1* は @prop:pcar-distributive です。 *パート 2* が続きます。$\mu$ のサブセットは $\mu$ から $2$ までの関数によって与えられます。

*パート 3.* $\mu \le \kappa$ を $M$ の基数とし、$M[G]$ に、ある $\beta < \mu$ から $\mu$ への関数 $f$ があると仮定します。次に、パート 1 による $f \in M$、および $\mu$ は $M$ の基数ではありません。これは矛盾です。他の方向はセクション 7.1 から明らかです。

*パート 4.* $\beta = \operatorname{cf}^{M[G]}(\lambda)$ にしましょう。続いて$\beta \le \operatorname{cf}^M(\lambda) \le \kappa$。 $\beta = \kappa$ の場合、両方とも $\kappa$ です。 $\beta < \kappa$ の場合、$M[G]$ の $\beta$ から $\lambda$ への cofinal 関数は、パート 1 によって $M$ にあります。つまり、$\operatorname{cf}^M(\lambda) \le \beta$ になります。
:::

ケース $\kappa = \omega_1$ には、@thm:cnch-force-ch のパート 1 が含まれています。

## κ の新しいサブセット

次に、両方の方法をまとめます。通常の枢機卿$\kappa$を修正。ポセット $\operatorname{Fn}(\lambda \times \kappa, 2, \kappa)$ は、$\kappa$ の新しいサブセット $\lambda$ を追加します。 $\kappa$クローズなので、$\kappa$までの枢機卿は安全です。 $(2^{<\kappa})^+$-ccが付いています。 $2^{<\kappa} = \kappa$ の場合、これは $\kappa^+$-cc であり、$\kappa^+$ 以降のすべての枢機卿も安全です。 @fig:pcar-spectrum の最初の行のように、2 つの部分が結合します。

::: figure fig:pcar-spectrum {fig=f9-pcar-spectrum width=0.95}
$M$ の無限基数が連続しています。クロージャは $\kappa$ までの基数を保護し、チェーン条件は $\theta$ 以降の基数を保護します。上: $\theta = \kappa^+$、すべての枢機卿が生き残ります。下：$\theta = \kappa^{+3}$。隙間にいる 2 人の枢機卿は保護されておらず、それらを取り除くポセットがあります。
:::

::: theorem thm:pcar-add-subsets (κ の λ 部分集合の追加)
$\kappa$ を $M$ の $2^{<\kappa} = \kappa$ を持つ $M$ の無限正規基数とし、$\lambda \ge \kappa$ を $M$ の基数とします。 $\mathbb{P} = \operatorname{Fn}(\lambda \times \kappa, 2, \kappa)^M$ とし、$G$ を $M$ ではなく $\mathbb{P}$ で汎用的にします。

1. $M$ と $M[G]$ は同じ基数を持ち、$M$ の各極限順序は両方のモデルで同じ共終性を持ちます。
2. $\mu < \kappa$ が $M$ の基数である場合、$\mu$ は $M$ と $M[G]$ に同じサブセットを持ちます。
3. $2^\kappa \ge \lambda$ は $M[G]$ で true です。
4. $M$ で $\lambda^\kappa = \lambda$ の場合、$M[G]$ では $2^\kappa = \lambda$ が真になります。
:::

::: proof
*パート 1 と 2。* $M$ では @lem:pcar-fn-closed と @cor:pcar-fn を使用します。ポセットは $\kappa$-closed で、$(2^{<\kappa})^+ = \kappa^+$ 以降、$\kappa^+$-cc が付いています。 @thm:pcar-closedまでに、$\kappa$までの枢機卿は枢機卿のままであり、$\kappa$までの共同ファイナリティも同様です。 @thm:pcar-cc と $\theta = \kappa^+$ では、$\kappa^+$ 以降も同様です。 $M$ では、$\kappa$ と $\kappa^+$ の間に基数はありません。パート2は@thm:pcar-closedのパート2です。

*パート 3.* 関数 $g = \bigcup G$ は、$\lambda \times \kappa$ から $2$ に移行します。 $\alpha < \lambda$ の場合は $g_\alpha(\xi) = g(\alpha, \xi)$ にします。 $\alpha \ne \beta$ と $D_{\alpha \beta}$ を、$p(\alpha, \xi) \ne p(\beta, \xi)$ を持つ $\xi < \kappa$ が存在する条件 $p$ のセットとし、両方とも定義します。 $M$にあります。密: $|p| < \kappa$ であるため、一部の $\xi < \kappa$ では、$(\alpha, \xi)$ も $(\beta, \xi)$ も $\operatorname{dom}(p)$ に含まれず、両方を異なる値で追加できます。ということで$g_\alpha \ne g_\beta$。 $M[G]$には、$\kappa$から$2$までの$\lambda$の異なる機能があります。

*パート 4.* $M$ では、各条件が空であるか、$\kappa$ から $(\lambda \times \kappa) \times 2$ までの関数の範囲です。つまり、$|\mathbb{P}| \le \lambda^\kappa = \lambda$。 @prop:pcar-power-bound により、$M[G]$ に $2^\kappa \le |\lambda^\kappa| = \lambda$ があり、$\lambda^\kappa$ は $M$ で計算されます。
:::

$\kappa = \omega$ の場合、条件 $2^{<\omega} = \omega$ は常に true であり、再び @thm:cnch-not-ch と @thm:cnch-continuum が存在します。

::: example ex:pcar-aleph-three (ℵ₁ のべき乗の値 ℵ₃)
$M$ で GCH を true とし、$\mathbb{P} = \operatorname{Fn}(\omega_3 \times \omega_1, 2, \omega_1)^M$ とします。つまり、$\kappa = \omega_1$と$\lambda = \omega_3$です。 $M$ で仮説を確認します。まずはCHの$2^{<\omega_1} = 2^{\aleph_0} = \aleph_1$。 2 番目は、$\aleph_1 < \operatorname{cf} \aleph_3$ 以降の @prop:cof-gch-powers による $\aleph_3^{\aleph_1} = \aleph_3$ です。それで:

- $\mathbb{P}$ は可算シーケンスの下で閉じられており、$\omega_2$-cc を持ちます。
- $M$ と $M[G]$ は同じ基数と同じ実数を持っているため、$M[G]$ では CH が true になります。
- $M[G]$の$2^{\aleph_1} = \aleph_3$。

したがって、$2^{\aleph_0} = \aleph_1$ は $2^{\aleph_1}$ を決定しません。これは第 8 章のイーストンの定理の最初のケースです。
:::

::: example ex:pcar-lost (別のモデル上の同じポーズ)
ここで、$2^{\aleph_0} = \aleph_2$ を $M$ にして、同じポーズを $\mathbb{P} = \operatorname{Fn}(\omega_3 \times \omega_1, 2, \omega_1)^M$ とします。まだ$\sigma$-closedです。したがって、$\omega_1$ は保存され、新しい実数は存在しません。ただし、$2^{<\omega_1} = \aleph_2$ では、$\omega_3$-cc しか入手できません。枢機卿の$\aleph_2$はギャップにあります。

それは失われます。 $x \in 2^\omega \cap M$ にしましょう。条件 $p$ は可算であるため、$p$ がどの $(0, \gamma + n)$ でも定義されないような制限順序数 $\gamma < \omega_1$ があります。すべての $n$ に対して $p(0, \gamma + n) = x(n)$ になるように $p$ を拡張できます。したがって、$M[G]$ では、各実際の $x$ は、ある極限順序数 $\gamma$ で行 $g_0$ に発生し、$\gamma \mapsto (g_0(\gamma + n))_{n \in \omega}$ は、$\omega_1$ のサブセットから $2^\omega \cap M$ へのマップです。このセットには、$M$ に $\aleph_2$ 要素が含まれています。つまり、$M[G]$の$|\omega_2^M| = \aleph_1$。

$\omega_3$-cc によって、他には何も失われません。 $M[G]$ の最初の基数は $\omega$、$\omega_1^M$、$\omega_3^M$、$\omega_4^M$ であり、$M[G]$ では CH が true になります。したがって、定理のパート 1 は失敗します。パート 3 の証明では、依然として $\omega_3^M$ に $\omega_1$ の異なるサブセットが与えられます。しかし、$\omega_3^M$ は現在 $\omega_2$ のみであるため、学習できるのは $2^{\aleph_1} \ge \aleph_2$ だけです。一般に、通常の $\kappa$ の場合、ポセット $\operatorname{Fn}(\kappa, 2, \kappa)$ は $2^{<\kappa}$ をサイズ $\kappa$ の順序数にします。
:::

::: check chk:pcar-closed
1. $I$ が無限で、$|I| \ge \aleph_\omega$ が $\aleph_\omega$ クローズではない $\operatorname{Fn}(I, 2, \aleph_\omega)$ はなぜですか?
2. ccc を使用した $\sigma$ クローズド ポセットは面白いですか? @exr:pcar-closed-antichainを使用してください。
3. $M$ で GCH を true とします。 $\aleph_3$、$\aleph_\omega$、$\aleph_{\omega + 1}$、$\aleph_{\omega_1}$、$\aleph_{\omega_3}$ のうち、$\kappa = \omega_2$ のパート 4 の仮説を満たす基数 $\lambda$ はどれですか?
4. 新しい実数がない場合、@ex:pcar-aleph-three のポーズセットはどの新しいセットを追加しますか?
:::
