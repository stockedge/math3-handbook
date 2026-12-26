---
title: 最小インナーモデル
---

$N$ を ZF を満たし、すべての順序数を含む推移的クラスとする。 $N$ にお住まいの方は、セクション 2.3 の構築をそこで行うことができます。彼女は $\emptyset$ から開始し、定義可能なサブセットを何度も形成し、$L_0^N, L_1^N, L_2^N, \dots$ から $N$ のステージを取得します。彼らは私たちのものと違いますか？ @prop:cstr-def-absolute によると、セットの定義可能なサブセットは、彼女と私たちにとって同じです。制限ステップは結合です。したがって、彼女も同じ段階を経なければなりません。

彼女が $\mathbf{L}$ に住んでいる場合、各セットはどこかの $L_\alpha$ にあることがわかります。彼女は「どのセットも組み立て可能です」と言っています。

::: definition def:cstr-v-equals-l (構築可能性の公理)
**構成可能性の公理**はステートメント $\forall x\, \exists \alpha\ (\alpha \text{ is an ordinal} \wedge x \in L_\alpha)$ です。 $\mathbf{V} = \mathbf{L}$ と書きます。
:::

文字 $\mathbf{V}$ と $\mathbf{L}$ はクラスですが、$\mathbf{V} = \mathbf{L}$ は集合論の言語で表現された 1 つの文です。その中に $L_\alpha$ が再帰の公式とともに書き出されます。

::: proposition prop:cstr-l-absolute (ステージは絶対的です)
$M$ を、累乗集合公理を持たない ZF の公理が真である推移クラスとする。次に、各順序数 $\alpha \in M$ に対して、$L_\alpha \in M$ および $L_\alpha^M = L_\alpha$ が得られます。これには、これらの公理の特定の有限リスト $\Lambda_L$ で十分です。
:::

::: proof
それぞれの順序数 $\alpha$ について、
$$ L_\alpha = \bigcup_{\beta < \alpha} \operatorname{Def}(L_\beta) . $$ {#eq:cstr-one-clause}
$\alpha = 0$ の場合、両側は空です。 $\alpha = \gamma + 1$ の場合、$\operatorname{Def}(L_\beta) = L_{\beta + 1}$ と $\beta \le \gamma$ のセットは、最後のセット $L_{\gamma + 1}$ のサブセットです。制限 $\alpha$ の場合、ステージ $L_{\beta + 1}$ の和集合は、$\alpha$ より下のすべてのステージの和集合です。したがって、@def:cstr-l の 3 つのケースが 1 つのルールで置き換えられます。

これは、関係 $\in$ を持つ $\mathbf{Ord}$ の再帰です。 $\alpha$ の前身は、セット $\alpha$ 自体を形成します。ステップはパラメーターなしの式で与えられます。$s$ がドメイン $\alpha$ を持つ関数の場合は $G(\alpha, s) = \bigcup \{\operatorname{Def}(s(\beta)) : \beta \in \alpha\}$、そうでない場合は $G(\alpha, s) = \emptyset$ です。 $\alpha, s \in M$ の場合、各 $\operatorname{Def}(s(\beta))$ は $M$ 内にあり、そこでは @prop:cstr-def-absolute によって同じ意味になります。 $M$の交換と合体により$G(\alpha, s) \in M$も、$M$は$G$が絶対です。 @thm:absm-recursion のパート 2 では、$\alpha \mapsto L_\alpha$ が $M$ にとって絶対であると述べています。 @rem:absm-finite-list と @prop:cstr-def-absolute についての同じ注釈により、証明では有限個の公理が使用されます。
:::

$M$ の意味でのクラス $\mathbf{L}$ は $\mathbf{L}^M = \bigcup_{\alpha \in M} L_\alpha$ です。したがって、$M$ の順序数のみに依存します。 $M$ にすべての順序数が含まれる場合は、$\mathbf{L}^M = \mathbf{L}$ になります。 $M$ が $M \cap \mathbf{Ord} = \delta$ とのセットの場合、$\delta$ は極限順序数、$\mathbf{L}^M = L_\delta$ になります。

::: theorem thm:cstr-minimal (L は最小の内部モデルです)
1. $\mathbf{V} = \mathbf{L}$ という文は $\mathbf{L}$ で true になります。
2. $N$ が内部モデルの場合は、$\mathbf{L} \subseteq N$ と $\mathbf{L}^N = \mathbf{L}$ になります。
:::

第 1 部は ZF の定理です。パート 2 では、$N$ は数式で与えられるため、これはスキーマです。

::: proof
*パート 1.* @thm:cstr-zf により、ZF の公理は $\mathbf{L}$ で真となり、$\mathbf{L}$ は推移的になります。 $x \in \mathbf{L}$にしましょう。順序数 $\alpha$ と $x \in L_\alpha$、および $\alpha \in \mathbf{L}$ があります。 $M = \mathbf{L}$ の @prop:cstr-l-absolute によって、$L_\alpha^{\mathbf{L}} = L_\alpha$ になります。したがって、「$x \in L_\alpha$」は $\mathbf{L}$ で true になります。 $x$ は $\mathbf{L}$ の要素であるため、$\mathbf{L}$ では $\forall x\, \exists \alpha\ x \in L_\alpha$ という文が true になります。

*パート 2.* $x \in \mathbf{L}$ を $x \in L_\alpha$ とします。次に、$N$ にはすべての順序数が含まれるため、$\alpha \in N$ になります。 $M = N$ の @prop:cstr-l-absolute により、$L_\alpha \in N$ になります。 $N$ は推移的であるため、$x \in N$。つまり$\mathbf{L} \subseteq N$。そして、$\mathbf{L}^N$ は、セット $L_\alpha^N = L_\alpha$ と $\alpha \in N$ の和集合です。これらはすべて段階です。
:::

@fig:cstr-minimal は 3 つの内部モデルのパート 2 を示しています。

::: figure fig:cstr-minimal {fig=f9-cstr-minimal width=0.95}
内部に$\mathbf{L}$を備えた3つのインナーモデル。これらは同じ順序数を持ちますが、幅が異なります。いずれかの構成可能セットを構築する人は、同じクラス $\mathbf{L}$ を取得します。
:::

$\mathbf{V} = \mathbf{L}$ を持つユニバースでは、$\mathbf{V}$ 自体より小さな内部モデルはありません。したがって、内部モデルでは、$\mathbf{V} = \mathbf{L}$ の否定が一貫していることを示すことができません。 1963 年のコーエンの方法はその逆で、モデルを大きくします。

::: corollary cor:cstr-v-equals-l (V = L は ZF に対して一貫しています)
1. 公理 $\mathbf{V} = \mathbf{L}$ を使用した理論 ZF が矛盾している場合、ZF は矛盾しています。
2. 公理 $\mathbf{V} = \mathbf{L}$ を使用した ZF は、選択の公理を証明します。
:::

::: proof
パート 1 では、@thm:absm-relative-consistency と $T = \mathrm{ZF}$、ZF の理論 $S$ および $\mathbf{V} = \mathbf{L}$、およびクラス $\mathbf{L}$ を使用します。クラスはパラメータのない式で与えられ、ZF はそれが空ではないことを証明します。 ZF は、ZF の各公理 $\varphi$ に対して @thm:cstr-zf によって $\varphi^{\mathbf{L}}$ を証明し、@thm:cstr-minimal によって $(\mathbf{V} = \mathbf{L})^{\mathbf{L}}$ を証明します。

パート 2 では、$x$ をセットとします。 $\mathbf{V} = \mathbf{L}$ によって、$x \in L_\alpha$、そして $x \subseteq L_\alpha$ を伴う無限の $\alpha$ が存在します。 @prop:cstr-levels のパート 4 までに、$L_\alpha$ と順序数の $|\alpha|$ の間に全単射があります。 $x$ という整った順序が得られます。したがって、各セットには適切な順序があり、これは選択の公理 (@thm:cho-equivalence) を意味します。
:::

したがって、ZF に一貫性がある場合、ZFC にも一貫性があります。選択公理は、以前には存在しなかった矛盾をもたらしません。パート 2 では、各セットが独自の適切な順序を取得します。セクション 3.2 はより良く行われており、クラス $\mathbf{L}$ 全体の 1 つの適切な順序を定義しています。

## Lのカージナルス

::: example ex:cstr-cardinals (枢機卿ではないかもしれない L の枢機卿)
$\omega_1^{\mathbf{L}}$ を、$\mathbf{L}$ が不可算と呼ぶ最小順順序数とします。したがって、$\mathbf{L}$ には、$\omega$ からの機能はありません。

$\mathbf{V}$ の各基数 $\kappa$ は、$\mathbf{L}$ の基数です。$\mathbf{L}$ が $\kappa$ からより小さい順序数への全単射を持っている場合、$\mathbf{V}$ は同じ全単射を持ちます。したがって、$\omega_1$ は、$\mathbf{L}$ および $\omega_1^{\mathbf{L}} \le \omega_1$ の不可算基数です。他の方向では失敗する可能性があります。 $\omega$ から $\omega_1^{\mathbf{L}}$ への機能はセットであり、$\mathbf{V}$ にはそのような機能がある場合がありますが、$\mathbf{L}$ には機能がありません。したがって、$\omega_1^{\mathbf{L}}$ は可算順序数です。

ZFC では、どちらのケースが当てはまるかを判断することはできません。 $\mathbf{V} = \mathbf{L}$の場合は$\omega_1^{\mathbf{L}} = \omega_1$。第 4 章と第 5 章では、$\omega$ から特定の順序数への新しい関数をモデルに追加します。このような拡張では、$\omega_1^{\mathbf{L}}$ は可算になります。
:::

同じ例は、絶対的ではないことを示しています。関数 $\alpha \mapsto L_\alpha$ は $\mathbf{L}$ と $\mathbf{V}$ で同じですが、関数 $\alpha \mapsto \omega_\alpha$ は同じである必要はありません。

::: pitfall
$\mathbf{L}$は小さくありません。各ステージで取得できる新しいセットはわずかですが、$\mathbf{L}$ は適切なクラスであり、すべての順序数が含まれています。 $\mathbf{V} = \mathbf{L}$ の場合、すべてのセットが含まれます。 ZFC には、$\mathbf{L}$ で一部のセットが欠落していることを示すものはありません。
:::

::: check chk:cstr-minimal
1. $N_1$ と $N_2$ を内部モデルとする。 $\mathbf{L} \subseteq N_1 \cap N_2$ を表示します。
2. $M$ を $M \cap \mathbf{Ord} = \delta$ による ZF の可算推移モデルとする。 $\mathbf{L}^M$とは何ですか? ZFのモデルでしょうか？
3. @thm:cstr-minimal のパート 2 の証明では、$N$ にすべての順序数が含まれている必要があるのはなぜですか?
4. 「$\mathbf{V} = \mathbf{L}$ は $\mathbf{L}$ で true」が定義上 true ではないのはなぜですか?
:::
