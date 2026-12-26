---
title: ゲーデルが証明したこと
---

連続体仮説は本当ですか?最後のセクションではそうは言っていません。 CH は 1 つの世界では真実であり、この世界は私たちの世界よりも小さいかもしれないと書かれています。しかし、問題の一部は、今や永遠に決定されています。 ZF 自体に矛盾がない限り、ZFC の公理から CH への反論を見つける人は誰もいないでしょう。

## 証拠の翻訳

::: theorem thm:gchl-consistency (ゲーデル: AC と GCH の相対的な一貫性)
ZF が一貫している場合、GCH を含む ZFC も一貫しています。公理 $\mathbf{V} = \mathbf{L}$ を追加しても、理論の一貫性は保たれます。
:::

::: proof
$S$ を公理 $\mathbf{V} = \mathbf{L}$ による理論 ZF とします。 @thm:gchl-choice と @thm:gchl-gch により、$S$ は選択公理と GCH を証明します。したがって、GCH および $\mathbf{V} = \mathbf{L}$ を使用した ZFC の各定理は、$S$ の定理になります。 @cor:cstr-v-equals-l により、$S$ の矛盾は ZF の矛盾を生じます。したがって、ZF に一貫性がある場合、$S$ にも一貫性があり、ZFC と GCH および $S$ のすべての部分にも一貫性があります。
:::

仮説は ZFC の一貫性ではなく、ZF の一貫性です。特に、*選択公理は ZF* に矛盾を追加しません。 ZF を信頼する場合は、ZFC と GCH も信頼できます。

定理は有限テキストに関する記述です。誰かが ZFC と GCH の公理からの $0 = 1$ の証明を見せてくれたとします。次に、次の手順を実行します。

1. 選択した公理と GCH の各使用を $\mathbf{V} = \mathbf{L}$ の証明で置き換えます。これにより、$S$ での $0 = 1$ の証明が得られます。
2. この証明の各行 $\varphi$ の代わりに $\varphi^{\mathbf{L}}$ を書き、論理の各ルールが正しいままになります (@thm:absm-relative-consistency)。
3. 相対化された各公理の前に、その証明を ZF (@thm:cstr-zf および @thm:cstr-minimal) で置きます。

最後の行は $(0 = 1)^{\mathbf{L}}$、つまり $0 = 1$ です。したがって、ZF には $0 = 1$ の証明があります。モデルがあるかどうか、または $\mathbf{V} = \mathbf{L}$ が true であるかどうかを尋ねるステップはありません。

::: corollary cor:gchl-no-refutation (反論できないもの)
ZF が一貫している場合、ZF は選択公理が偽であることを証明せず、ZFC は $2^{\aleph_0} \ne \aleph_1$ を証明しません。
:::

::: proof
ZF が選択公理の否定を証明した場合、ZFC は矛盾し、定理によれば ZF も矛盾します。 2 番目のステートメントも同様に証明されます。
:::

これはCHの独立性の半分です。残りの半分は、ZFCはCHを証明していないと述べています。内部モデルでは、$\mathbf{L}$ がここで行った方法ではこれを示すことができません。ある式が定義する内部モデルにおいて ZFC が CH が偽であることを証明するとします。 ZFC と $\mathbf{V} = \mathbf{L}$ もこれを証明します。ただし、$\mathbf{V} = \mathbf{L}$ の下では、唯一の内部モデルは $\mathbf{L}$ 自体 (@thm:cstr-minimal) であり、そこでは CH が true になります。新しいアイデアが必要であり、それが第 4 章から第 6 章の主題になります。

::: remark rem:gchl-true
$\mathbf{V} = \mathbf{L}$ を新しい公理として採用すべきでしょうか?多くの質問に答え、すべてのセットの明確な全体像を示します。多くの集合論者はノーと言います。公理は、定義で与えられる集合以外の集合は存在しないと述べており、これが任意の部分集合の考え方を制限します。次のサブセクションと第 10 章では大型枢機卿について考察しますが、そこでもう 1 つの理由がわかります。数学は証明によってこの問題を決定しません。
:::

## L の大きな枢機卿

[[inaccessible-cardinal|inaccessiblecardinal]] は数えられない、規則的な、強力な制限 (@def:cum-inaccessible) です。それが不可算、規則的、および限界基数である場合、それは弱くアクセスできません。そのような枢機卿は$\mathbf{L}$で生き残るでしょうか？

::: proposition prop:gchl-inaccessible (アクセスできない枢機卿はLに下がります)
$\kappa$ を弱くアクセスできない基数とします。すると、「$\kappa$ はアクセスできません」は $\mathbf{L}$ に当てはまり、$L_\kappa$ は ZFC と $\mathbf{V} = \mathbf{L}$ のモデルになります。
:::

::: proof
*通常。* $\mu < \kappa$ と $f \in \mathbf{L}$ を $\mu$ から $\kappa$ までの関数とします。次に、$f$ も $\mathbf{V}$ の関数であり、$\kappa$ はそこに正規です。したがって、$f$ の値は $\kappa$ で制限されます。これは絶対的なものなので、$\mathbf{L}$ では $\kappa$ が正規です。同様に、$\kappa$ は $\mathbf{L}$ の枢機卿です。 $\mathbf{L}$ の $\omega$ から $\kappa$ への関数は、$\mathbf{V}$ の関数になるため、$\mathbf{L}$ では数えられません。

*制限* $\mu < \kappa$ を $\mathbf{L}$ の無限基数とします。 $\mathbf{V}$では$\kappa$が限界基数なので、$\mu < \nu < \kappa$では$\mathbf{V}$の基数$\nu$が存在します。 @ex:cstr-cardinals により、$\nu$ は $\mathbf{L}$ の枢機卿です。したがって、$\mathbf{L}$という意味での$\mu$の後継はせいぜい$\nu$であり、$\kappa$以下になります。

*強力な制限。* $\mathbf{L}$ には GCH (@thm:gchl-gch) があります。したがって、$\mathbf{L}$ は $2^\mu = \mu^+$ と言い、これが $\kappa$ を下回っていることがわかります。したがって、「$\kappa$ は強力な制限である」は $\mathbf{L}$ にも当てはまります。

*モデル $L_\kappa$。* @prop:cstr-l-kappa により、$L_\kappa$ は、おそらくべき乗集合の公理を除く ZF のすべての公理と $\mathbf{V} = \mathbf{L}$ を満たします。私たちは$\mathbf{L}$で働き、$x \in L_\kappa$にさせます。次に、$\mathbf{L}$ の無限基数 $\alpha < \kappa$ の場合は $x \subseteq L_\alpha$ です。 @ex:gchl-powers と同様に、$L_\alpha$ の各サブセットは、$\gamma = (\alpha^+)^{\mathbf{L}} < \kappa$ の $L_\gamma$ にあります。したがって、$\{y \in L_\gamma : y \subseteq x\}$ は、$L_\kappa$ における $x$ の冪集合であり、$L_{\gamma + 1} \subseteq L_\kappa$ の要素です。 $L_\kappa$ by @thm:gchl-choice の選択は true です。
:::

したがって、$\mathbf{V} = \mathbf{L}$ は小さな大きな基数を削除しません。アクセスできない基数を持つ ZFC が一貫している場合、アクセスできない基数を持つ ZFC と $\mathbf{V} = \mathbf{L}$ も同様です。第 10 章では、これが遅くとも測定可能な基数で終わることが示されています。そのうちの 1 つが存在する場合は、$\mathbf{V} \ne \mathbf{L}$ になります。

アクセスできない枢機卿が存在することを証明できるでしょうか?そうでない場合、それらが害を及ぼさないことを証明できますか?これらは 2 つの質問です。 「アクセスできない基数がある」という文には I を書き、理論 $T$ が矛盾しないという算術の文には $\operatorname{Con}(T)$ と書きます。

::: proposition prop:gchl-inaccessible-strength (存在と一貫性)
1. ZFC が一貫している場合、ZFC は I を証明しません。
2. ZFC と I が一致する場合、ZFC は文 $\operatorname{Con}(\mathrm{ZFC}) \to \operatorname{Con}(\mathrm{ZFC} + \mathrm{I})$ を証明しません。
:::

::: proof
ZFC と I は $\operatorname{Con}(\mathrm{ZFC})$ を証明します。実際、$\kappa$ にはアクセスできないようにしてください。すると、$V_\kappa$ は ZFC (@thm:cum-inaccessible-model) のモデルとセットであり、モデルとの理論は一致します。 @sec:cum-inaccessible が説明しているように、ZFC はこの議論を実行できます。 ZFC は、集合 $\omega$ の和と積によって算術を解釈します。したがって、第 2 不完全性定理は ZFC に当てはまり、I を含む ZFC にも当てはまります。

*パート 1.* ZFC が I を証明する場合、ZFC は $\operatorname{Con}(\mathrm{ZFC})$ を証明します。ゲーデルの第 2 不完全性定理 (@thm:inc-second) により、ZFC は矛盾します。

*パート 2.* ZFC がその含意を証明すると仮定します。 ZFC と I はその仮説を証明するため、ZFC と I は $\operatorname{Con}(\mathrm{ZFC} + \mathrm{I})$ を証明します。これは、それ自体の一貫性を証明する理論です。第 2 不完全性定理により、矛盾します。
:::

パート 2 を @thm:gchl-consistency と比較してください。 AC、GCH、$\mathbf{V} = \mathbf{L}$ については、新たな矛盾が生じないことを証明できます。 I の場合、ZFC と I が矛盾しない限り、たとえすべての ZFC を使用したとしても、そのような証明は存在しません。つまり、厳密にはIを搭載したZFCの方が強いという理論です。ある人は、より高い*一貫性強度*を持つと言います。セクション 7.7 では少なくともこの強度を持つ木に関する記述があり、第 10 章では限外フィルターに関する記述があり、セクション 11.8 では実数のセットに関する記述があります。

::: check chk:gchl-consistency
1. 誰かが ZFC と GCH の矛盾を発見しました。 ZF は今後どうなるでしょうか?
2. @thm:gchl-consistency の証明にセットである ZF のモデルが必要ないのはなぜですか?
3. $\mathbf{L}$ では $\kappa$ にアクセスできないようにします。 $\kappa$ は $\mathbf{V}$ の枢機卿でなければなりませんか?
4. @prop:gchl-inaccessible の証明のどの部分が、$\omega_1$ などの後継基数に対して失敗しますか?
:::
