---
title: 一般化された連続体仮説
---

これで、@sec:gchl-opening の質問に答えることができます。私たちが知る限り、数え切れないほどの段階で本物の$x$が現れるかもしれません。私たちはそれを可算サブモデルで捉え、崩壊によってそれを可算段階に降ろします。

## 枢機卿の一部は早く来る

::: lemma lem:gchl-subsets ($\kappa$ のサブセットは $\kappa^+$ の前に表示されます)
$\mathbf{V} = \mathbf{L}$ と仮定します。 $\kappa$ を無限基数とし、$A \subseteq \kappa$ とします。続いて$A \in L_{\kappa^+}$。
:::

::: proof
$\mathbf{V} = \mathbf{L}$ によって、セット $A$ は何らかの段階にあります。 @prop:cstr-l-kappa のパート 1 には、$A \in L_\delta$ および $\sigma$ が $L_\delta$ で真となるような極限順序数 $\delta > \kappa$ があります。

*サイズ $\kappa$ のサブモデル。* セット $\kappa \cup \{A\}$ は $L_\delta$ のサブセットで、サイズは $\kappa$ です。選択の公理は true (@thm:gchl-choice) です。したがって、レーヴェンハイムとスコレムの下向き定理を一般形式 (@rem:lsk-downward-general) で使用できます。それはセット $X$ を与えます
$$ \kappa \cup \{A\} \subseteq X, \qquad (X, \in) \preccurlyeq (L_\delta, \in), \qquad |X| = \kappa . $$

*崩壊。* @thm:gchl-condensation によれば、崩壊はある極限順序 $\beta$ の同型写像 $\pi : X \to L_\beta$ です。集合 $\kappa$ は、$X$ の推移的なサブセットです。つまり、$\gamma < \kappa$ ごとに $\pi(\gamma) = \gamma$ になります。 $A \subseteq \kappa \subseteq X$ として、次のようになります。
$$ \pi(A) = \{\pi(\gamma) : \gamma \in A \cap X\} = \{\gamma : \gamma \in A\} = A . $$
つまり、$A \in L_\beta$。

*高さ* マップ $\pi$ は全単射なので、$|L_\beta| = |X| = \kappa$ です。順序数 $\beta$ は無限なので、$|\beta| = |L_\beta| = \kappa$ by @prop:cstr-levels。つまり、$\beta < \kappa^+$、および$A \in L_\beta \subseteq L_{\kappa^+}$です。
:::

@fig:gchl-real は、$A$ の代わりに実数を使用して、$\kappa = \omega$ のケースを示します。

::: figure fig:gchl-real {fig=f9-gchl-real width=0.95}
大舞台$L_\delta$で見つけた本物の$x$。可算サブモデル $X$ には、すべての自然数と $x$ が含まれます。崩壊は $X$ を可算ステージ $L_\beta$ に運びますが、$x$ は移動しません。つまり、$x$ は $L_\beta$ にあり、$\omega_1$ よりも前から常に存在していました。
:::

この証拠は、大舞台における $A$ の定義が間違っていた、あるいは役に立たなかったとは言っていません。小さな段階を超えて第二の定義があると書かれています。最初の定義のパラメータ $p$ は他のセット $\pi(p)$ に移動し、小さなステージは $\pi(p)$ について、大きなステージが $p$ について語ることと同じになります。

::: theorem thm:gchl-gch (ゲーデル: GCH は L で成り立つ)
$\mathbf{V} = \mathbf{L}$ と仮定します。次に、無限基数 $\kappa$ ごとに $2^\kappa = \kappa^+$ になります。
:::

::: proof
@lem:gchl-subsets、$\mathcal{P}(\kappa) \subseteq L_{\kappa^+}$ による。 $L_{\kappa^+}$のサイズは$\kappa^+$(@prop:cstr-levels)です。つまり$2^\kappa = |\mathcal{P}(\kappa)| \le \kappa^+$。カントールの定理により、$2^\kappa > \kappa$なので、$2^\kappa \ge \kappa^+$となります。
:::

どちらのステートメントも、公理 $\mathbf{V} = \mathbf{L}$ を使用した ZF の定理です。 @thm:gchl-choice が証明しているため、選択公理は余分な仮説ではありません。

## 質問に対する答え

$\kappa = \omega$ にしましょう。 $\mathbf{V} = \mathbf{L}$ の下では、各実数は $L_{\omega_1}$ にあるため、各実数は可算段階で表示されます。 $\omega_1$ 以降、および $\mathfrak{c} = \aleph_1$ には新しいリアルはありません。 @sec:gchl-openingのケース1です。

各可算段階では実数が欠落しており、この実数は後の可算段階で発生します。したがって、$L_{\alpha + 1}$ に新しい実数が含まれる可算 $\alpha$ は、$\omega_1$ では無制限になります。新しい現実は各ステップで得られるわけではありません。 $\alpha$ と $L_\beta$ を @ex:gchl-collapse-omega-two と同様にします。 $L_{\omega_2}$ では、各実数が $L_{\omega_1}$ にあるのは事実です。したがって、$L_\beta$ では、各実数が $L_\alpha$ にあることは事実であり、ステージ $\alpha$ と $\beta$ の間に新しい実数が来ることはありません。レアル相場には波があり、$\omega_1$を下回る最後の波はありません。

::: example ex:gchl-powers (すべての力は知られている)
$\mathbf{V} = \mathbf{L}$ と仮定します。実数 $\aleph_1$、$\omega_1$ のサブセット番号 $\aleph_2$、および $\omega_\omega$ のサブセット番号 $\aleph_{\omega + 1}$。 GCH は他の基数 (@prop:cof-gch-powers) を使用して累乗も計算します。$\omega$ から $\omega_1$ までの $\aleph_1^{\aleph_0} = \aleph_1$ 関数と、$\omega$ から $\omega_\omega$ までの $\aleph_\omega^{\aleph_0} = \aleph_{\omega + 1}$ 関数があります。基数の算術で未解決のままのものは何もありません。

実数のセットの番号は $2^{\aleph_1} = \aleph_2$ です。どの段階で登場するのでしょうか？ $S \subseteq \mathcal{P}(\omega)$にしましょう。 @lem:gchl-subsets、$\mathcal{P}(\omega) \subseteq L_{\omega_1}$ による。したがって、$S$ は $L_{\omega_1}$ のサブセットであり、これはサイズ $\aleph_1$ の推移的なセットです。補題の証明は、$\kappa$ の代わりに $L_{\omega_1}$ で機能します。 $S \in L_{\omega_2}$ となります。
:::

この例の議論は一般的なものです。 $T$ がサイズ $\kappa$ および $A \subseteq T$ の推移的なセットである場合、$\mathbf{V} = \mathbf{L}$ の下では、$T$ と $A$ の両方が $L_{\kappa^+}$ 内にあります。したがって、$L_{\kappa^+}$ には、推移閉包に最大 $\kappa$ 要素と $H(\kappa^+) = L_{\kappa^+}$ が含まれるセットが正確に含まれます。

*$\mathbf{V} \ne \mathbf{L}$ の場合はどうなるでしょうか?* 次に、定理は内部モデルについて説明します。 $\mathbf{L}$ では、文 AC と GCH は true であり、$\mathbf{L}$ には独自の基数があります。 $\mathbf{L}$ の実数はすべて、$\gamma = \omega_1^{\mathbf{L}}$ の $L_\gamma$ にあり、この順序数は可算 (@ex:cstr-cardinals) である可能性があります。 $\mathbf{V}$ では、さらに多くの実数が存在する可能性がありますが、定理はその数について何も述べていません。

::: pitfall
この証明は、$\omega_1$ のサブセット $B$ および可算サブモデルでは機能しません。ここでは、$\pi(B) = B \cap \alpha$ by @eq:gchl-restrict、そしてこれは、$B$ が $\omega_1$ で無制限である場合の別のセットです。 $\kappa$ のサブセットをその場所に保持するには、$\kappa \subseteq X$ が必要なので、$X$ には少なくとも $\kappa$ 要素が含まれます。これが、境界が $\kappa^+$ であり、それより小さくない理由です。
:::

::: check chk:gchl-gch
1. @lem:gchl-subsets の証明では、$\kappa$ が基数であり、$\omega + \omega$ のような順序数ではないことがどこで使用されていますか?
2. 証明では $A \in X$ を使用します。 $\kappa \subseteq X$ ではなく $A \notin X$ だと何が問題になるのでしょうか?
3. $\mathbf{V} = \mathbf{L}$ と仮定します。 $\omega$ から $\omega$ までのすべての関数はどの段階で見つかりますか?
4. 証明一般の $\delta$ が基数ではないのはなぜですか?
:::
