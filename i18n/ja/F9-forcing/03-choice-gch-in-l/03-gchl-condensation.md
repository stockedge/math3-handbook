---
title: 結露
---

大きなステージ $L_\delta$ を取り上げ、選択された部分 $X$ が同じ文を満たすように、数え切れないほど多くの要素を選択します。 $X$のセットは隙間だらけです。これには $\omega_1$ が含まれていますが、可算順序数のほとんどが欠落しています。次に、隙間を閉じます。何が得られるでしょうか？

$V_\delta$ または $H(\theta)$ のサブモデルの場合、答えは「何らかの可算推移集合」(@prop:absm-submodels) です。私たちはその中でどの文が正しいかは学びますが、どの集合が正しいかは学びません。 $\mathbf{L}$ の場合、答えははるかに優れています。結果は、順序数 $\beta$ に対して $L_\beta$ になります。各高さの構築可能な世界は 1 つだけです。

## 補題

拡張性が真である集合 $X$ の崩壊 (@lem:absm-collapse) を思い出してください。これは、$(X, \in)$ から推移集合への同型写像 $\pi$ であり、次のように与えられます。
$$ \pi(x) = \{\pi(y) : y \in x \cap X\} . $$ {#eq:gchl-collapse}

::: theorem thm:gchl-condensation (凝縮補題)
ZF は次のことを証明しています。 $\delta$ を $L_\delta$ で $\sigma$ が true となるような順序数とし、$(X, \in) \preccurlyeq (L_\delta, \in)$ とします。 $\pi : X \to M$ を $X$ の崩壊とします。次に:

1. 指値順序 $\beta \le \delta$ の場合は $M = L_\beta$、$\beta$ は $X \cap \delta$ の注文タイプです。
2. $T \subseteq X$ が推移的なセットの場合、各 $x \in T$ に対して $\pi(x) = x$。
3. $x, y \in X$ の場合、$\pi(x) <_{\mathbf{L}} \pi(y)$ の場合に限り、$x <_{\mathbf{L}} y$ があります。
:::

この定理を **凝縮補題** と呼びます。 @fig:gchl-condensation がそれを示しています。

::: figure fig:gchl-condensation {fig=f9-gchl-condensation width=0.95}
凝縮補題。左側は、ギャップのある $L_\delta$ のサブモデル $X$ です。低域部分 $T$ は推移的でギャップがありません。コラプス $\pi$ がギャップを埋めます。結果は、$\beta \le \delta$ を含むステージ $L_\beta$ となり、$T$ はそのままになります。
:::

::: proof
ステージ $L_\delta$ は推移的であるため、拡張性が当てはまります。$X$ でも同様です。崩壊は存在する。そのイメージ $M$ は推移集合であり、$\pi$ は $(X, \in)$ から $(M, \in)$ への同型写像です。

*パート 1.* 文 $\sigma$ は $L_\delta$ で true です。 $X$ は基本サブモデルであるため、$X$ にも当てはまります。同型構造は同じ文 (@thm:fol-isomorphism-invariance) を満たすため、$M$ では $\sigma$ が真になります。 @thm:cstr-recognition、極限順序数 $\beta = M \cap \mathbf{Ord}$ の場合は $M = L_\beta$。

「$x$ は順序数」という式は $\Delta_0$ です。 $x \in X$にしましょう。次に、$x$ は、式が $L_\delta$ の $x$ に当てはまる場合、および $X$ の $x$ に正確に当てはまる場合に、順序数になります。これは、$M$ の $\pi(x)$ が当てはまる場合、および $\pi(x)$ が順序数である場合に正確に当てはまります。したがって、$\pi$ は $X \cap \delta$ を $\beta$ にマップし、順序を維持します。これは、$\beta$ が $X \cap \delta$ の注文タイプであることを示しています。逆マップ$j : \beta \to \delta$が増えています。 $\delta < \beta$ だとします。次に、$j$ は $\beta$ を $\delta \subseteq \beta$ にマッピングするため、$j(\delta) \ge \delta$ と @lem:wo-increasing がマッピングされます。ただし、$j$ の値はすべて $\delta$ より小さくなります。つまり$\beta \le \delta$。

*パート 2.* これは @lem:absm-collapse のパート 2 です。

*パート 3.* 文 $\sigma$ は、$L_\delta$ と $L_\beta$ で true です。したがって、@prop:gchl-order-absolute の式 $\vartheta$ は、両方の順序 $<_{\mathbf{L}}$ を定義します。 $x, y \in X$ の場合、$\vartheta(x, y)$ は、$X$ で真である場合に正確に $L_\delta$ で真となり、$\vartheta(\pi(x), \pi(y))$ が $L_\beta$ で真である場合に正確に当てはまります。
:::

証明で $X \preccurlyeq L_\delta$ がどのように使用されているかを見てください。拡張性、$\sigma$、「$x$ は順序数である」、および $\vartheta$ の 4 つの式について、$X$ と $L_\delta$ の合意が必要です。レーベンハイムとスコレムの定理により追加コストなしで完全な初等サブモデルが得られるため、完全な初等サブモデルを使用します。

集合 $X$ 自体は一般に推移的ではなく、ステージでもありません。あるのはその崩壊だけだ。そして、$\pi$ は $X$ の多くの要素を移動します。 $x$ が $X$ のサブセットである推移的なセット内にある場合、要素 $x$ をその場所に保持します。 $x$ が $X$ にあるだけでは十分ではありません。

::: remark rem:gchl-condensation-all
結論 $M = L_\beta$ は、$\sigma$ [@devlin1984] の有無にかかわらず、各極限順序数 $\delta$ に対して真です。この場合、すべての極限段階で真となる文を書きますが、その公理は $\sigma$ の公理よりもはるかに弱いです。これは必要ありません。各順序数の上には、$L_\delta$ の $\sigma$ を含む $\delta$ があり、いつでもそのような $\delta$ を選択できます。
:::

## ω₁はどうなるの？

::: example ex:gchl-collapse-omega-two ($L_{\omega_2}$ の可算サブモデル)
$\mathbf{V} = \mathbf{L}$ と仮定します。基数 $\omega_2$ は正規であるため、$L_{\omega_2}$ (@prop:cstr-l-kappa) では $\sigma$ が真になります。 $X \preccurlyeq L_{\omega_2}$ を可算とします。

*数値。* Tarski と Vaught (@thm:lsk-tarski-vaught) のテストによると、$X$ の要素から $L_{\omega_2}$ で定義できる $L_{\omega_2}$ の各要素は、$X$ にあります。つまり、$\omega \subseteq X$と$\omega \in X$です。

*可算順序数。* $\gamma \in X$ を可算順序数 $\gamma > 0$ とします。 $\omega$ から $\gamma$ への関数 $f$ があります。 $H(\omega_1)$ と $H(\omega_1) = L_{\omega_1}$ by @exr:cstr-h-omega-one にあります。したがって、$L_{\omega_2}$は「$\omega$から$\gamma$への機能がある」を満たします。次に、そのような $f$ の一部は $X$ にあり、すべての値 $f(n)$ は $X$ にあります。ということで$\gamma \subseteq X$。

これは、$X \cap \omega_1$ が推移的であることを示しています。つまり、通常の $\alpha$ です。これは、$X$ と同様に可算であり、$\gamma \in X$ は $\gamma + 1 \in X$ を与えるため、極限順序数です。

*順序数 $\omega_1$。* $\omega$ から $\omega_1$ への関数は存在しません。より小さい順序数 $\gamma > 0$ の場合は、$L_{\omega_2}$ に関数があります。したがって、$\omega_1$ は $L_{\omega_2}$ および $\omega_1 \in X$ で定義できます。

*崩壊。* @thm:gchl-condensation により、崩壊は $\pi : X \to L_\beta$ であり、$\beta$ は可算極限順順序数です。順序数 $\alpha$ は $X$ の推移的なサブセットであるため、$\gamma < \alpha$ の場合は $\pi(\gamma) = \gamma$ になります。今、@eq:gchl-collapseは与えます
$$ \pi(\omega_1) = \{\pi(\gamma) : \gamma \in X \cap \omega_1\} = \{\gamma : \gamma < \alpha\} = \alpha . $$
$L_\beta$ では、順序数 $\alpha$ は最初の不可算順序数です。外から見ると、それが可算であることがわかります。

*$\omega_1$ のサブセット。* $A \in X$ および $A \subseteq \omega_1$ とします。同じように
$$ \pi(A) = \{\pi(\gamma) : \gamma \in A \cap X\} = A \cap \alpha . $$ {#eq:gchl-restrict}
崩壊により、$A$ が $\alpha$ で切断されます。実際の $x \in X$ の場合、何も切り取られません。$x \subseteq \omega \subseteq X$ 以降、$\pi(x) = x$ になります。
:::

この例の最後の 2 行は何度も使用されています。 *有界セットは残り、$\omega_1$ のサブセットは $\alpha$ で切り取られます。* 最初のステートメントは、次のセクションで GCH を示します。 2 つ目は、@sec:gchl-diamond における Jensen の原則を示しています。

::: pitfall
順序数 $\beta$ は、$\alpha$ よりもはるかに大きくなる可能性があります。この例では、$\alpha$ は $L_\beta$ の $\omega_1$ であり、$L_\beta$ の多くの順序数がその上にあります (たとえば、$\alpha + \alpha$)。 2 つの文字は異なる働きをします。$\alpha$ は $X$ にギャップが生じ始める場所であり、$\beta$ は小さな世界の高さです。
:::

::: check chk:gchl-condensation
1. $X \preccurlyeq L_{\omega_2}$ を $\mathbf{V} = \mathbf{L}$ の下で数えられるものとします。 $\pi(\omega_1 + 5)$とは何ですか? $\pi(\omega_1 \cdot 2)$とは何ですか？
2. $\{\omega_1\} \subseteq X$ は $X$ の推移的なサブセットですか? @thm:gchl-condensation のパート 2 は $\omega_1$ について何と言っていますか?
3. $\mathbf{V} = \mathbf{L}$ の場合、可算 $X \preccurlyeq L_{\omega_1}$ の崩壊はどの集合ですか?
4. $X \preccurlyeq V_{\omega + \omega}$ を可算とします。その崩壊は$V_\beta$程度と言えるでしょうか？
:::
