---
title: 演習
---

::: exercise exr:cuho-term-of-derivation {level=1}
これらの導出の証明項を@alg:cuho-extractによるF2のテキスト形式で与え、各項の種類を与えてください。 `cuho -extract` で答えを確認してください。

1. `(impI 1 {(p → q) → ((p ∧ r) → (q ∧ r))} (impI 2 {(p ∧ r) → (q ∧ r)} (andI {q ∧ r} (impE {q} (hyp 1 {p → q}) (andE1 {p} (hyp 2 {p ∧ r}))) (andE2 {r} (hyp 2 {p ∧ r})))))`
2. `(impI 1 {(p ∨ q) → (q ∨ p)} (orE 2 3 {q ∨ p} (hyp 1 {p ∨ q}) (orI2 {q ∨ p} (hyp 2 {p})) (orI1 {q ∨ p} (hyp 3 {q}))))`
3. `(impI 1 {¬¬(p ∨ ¬p)} (impE {⊥} (hyp 1 {¬(p ∨ ¬p)}) (orI2 {p ∨ ¬p} (impI 2 {¬p} (impE {⊥} (hyp 1 {¬(p ∨ ¬p)}) (orI1 {p ∨ ¬p} (hyp 2 {p})))))))`
:::

::: exercise exr:cuho-derivation-of-term {level=1}
各仮定とそれを解消するルールにラベルを付けて、これらの閉じた項の導出を描画します。

1. $\lambda x{:}p \to q \to r.\lambda y{:}q.\lambda z{:}p.x z y$
2. $\lambda f{:}p \to q.\lambda a{:}p.(\lambda g{:}p \to q.\lambda b{:}p.g b) f ((\lambda c{:}p.c) a)$

第二項にはリデックスがあります。それらが派生する過程での回り道を見つけて、その通常の形を与えます。
:::

::: exercise exr:cuho-three-p {level=1}
1. $p \to p \to p$ 型の閉じた正規項をリストします。ラベルの名前までに、数式には正規導出がいくつありますか?
2. タイプ $(p \to p) \to p \to p$ が無限に多くの閉じた正規項を持っていることを示します。第 2 章のどの補題にそれらがリストされていますか?
:::

::: exercise exr:cuho-de-morgan {level=2}
1. $\neg(p \vee q) \to \neg p \wedge \neg q$、$\neg p \wedge \neg q \to \neg(p \vee q)$、$\neg p \vee \neg q \to \neg(p \wedge q)$ 型の閉項を与えます。
2. $\neg(p \wedge q) \to \neg p \vee \neg q$ を反論する 3 つの世界を持つクリプキ モデルを与えてください。 `cuho -kripke`で確認してください。
:::

::: exercise exr:cuho-remove-detour {level=2}
$M$ を用語とします
$$ \begin{aligned} &(\lambda f{:}(p \to p) \vee q \to q \vee (p \to p).f(\operatorname{inl}_q(\lambda y{:}p.y))) \\ &\quad (\lambda s{:}(p \to p) \vee q.\operatorname{case} s \operatorname{of} \operatorname{inl} u \Rightarrow \operatorname{inr}_q u \mid \operatorname{inr} v \Rightarrow \operatorname{inl}_{p \to p} v). \end{aligned} $$

1. $M$ の型を与え、その導出を求めます。
2. $M$ を @alg:cuho-normalize で正規化します。それぞれの迂回路の種類と、各ステップの後の派生を与えてください。
3. 正規形は論理和のどちら側を証明しますか? `cuho -normalize`でトレースを確認してください。
:::

::: exercise exr:cuho-search-by-hand {level=2}
$((p \to q) \to r) \to q \to r$ および $\neg\neg(\neg\neg p \to p)$ で @alg:cuho-inhabit を手動で実行します。 2 つの検索ツリーを描画し、用語を指定して、`cuho -inhabit` の出力と比較します。 2 番目のツリーでは、どの目標が失敗しますか?そしてその理由は何ですか?
:::

::: exercise exr:cuho-kripke-refute {level=2}
それぞれの公式を否定するクリプキモデルを見つけて、どの世界がそれを強制法しないかを言います。

1. $(p \to q) \vee (q \to p)$
2. $((p \wedge q) \to r) \to (p \to r) \vee (q \to r)$
3. $\neg\neg(p \vee q) \to \neg\neg p \vee \neg\neg q$
4. $(\neg\neg p \to p) \to p \vee \neg p$

各モデルは`cuho -kripke`でご確認ください。
:::

::: exercise exr:cuho-disjunction-use {level=2}
1. @prop:cuho-disjunction と真理値表を使用して、$\nvdash_{\mathrm{i}} (p \to q) \vee (q \to p)$ と $\nvdash_{\mathrm{i}} \neg p \vee \neg\neg p$ を示します。ただし、どちらの式も古典的なトートロジーです。
2. 同じ引数で $\nvdash_{\mathrm{i}} \neg\neg p \to p$ を示すことができますか?この章のどの方法がそれを示していますか?
:::

::: exercise exr:cuho-twenty {level=2 compute=true}
`cuho -twenty` を実行すると、20 個の式ごとに項またはカウンターモデルが出力されます。

1. $(\neg q \to \neg p) \to p \to q$ と $((p \to q) \to q) \to (q \to p) \to p$ の対抗モデルがそれらを反論しているかどうかを手動で確認してください。
2. $\neg\neg\neg p \to \neg p$ と $(\neg\neg p \to \neg\neg q) \to \neg\neg(p \to q)$ の項にこれらのタイプがあることを手動で確認してください。
3. 項のない 5 つの公式はそれぞれ古典的なトートロジーです。 $(\neg p \to p) \to p$ の場合、その二重否定が項または `cuho -inhabit` とともに存在することを示します。
:::

::: exercise exr:cuho-lean-terms {level=2 lean=true}
Leanでは、これらの命題を戦術ではなく用語で証明します。 `fun`、匿名コンストラクター `⟨_, _⟩`、`.1`、`.2`、`Or.inl`、`Or.inr`、`Or.elim`、および `absurd` を使用します。

1. `(p → q) ∧ (q → r) → p → r`
2. `p ∨ q → q ∨ p`
3. `¬(p ∨ q) → ¬p ∧ ¬q` および `¬p ∨ ¬q → ¬(p ∧ q)`
4. `p → ¬p → q`

`#print axioms` を使用して、公理を使用する証明がないことを確認します。次に、`¬¬p → p` を `Classical.byContradiction` で証明し、`#print axioms` が出力する内容とその理由を述べます。
:::

::: lean exr:cuho-lean-terms
:::

::: exercise exr:cuho-negative-compute {level=2 compute=true}
1. $(p \wedge \neg q)^{\mathrm{N}}$、$(\neg\neg p \to p)^{\mathrm{N}}$、$(p \vee \neg p)^{\mathrm{N}}$を@def:cuho-negativeで計算し、`Negative`で確認します。
2. @sec:cuho-classical の $(\neg\neg p \to p)^{\mathrm{N}}$ の用語には、$\operatorname{abort}$ が含まれます。 $\operatorname{abort}$ を使用せずに、同じタイプの短いクローズタームを検索します。
3. @alg:cuho-inhabit を検索すると、なぜ最初に長期語が検索されるのですか?
:::

::: exercise exr:cuho-stable-facts {level=2}
式 $C$ および $D$ に対して、これらのタイプの閉項を与えます。最初の 2 つは、@lem:cuho-stable の証明にある事実ですが、テキスト内に用語はありません。

1. $\neg\neg(C \wedge D) \to \neg\neg C$
2. $\neg\neg(C \to D) \to C \to \neg\neg D$
3. $\neg\neg C \wedge \neg\neg D \to \neg\neg(C \wedge D)$
:::

::: exercise exr:cuho-glue {level=3}
この演習では、クリプキ モデルを使用した論理和特性 (@prop:cuho-disjunction) を証明します。

1. $w$ をクリプキ モデル $K$ の世界とし、$K_w$ を世界 $v \geq w$、順序および $K$ のマップ $V$ を持つモデルとする。 $K_w$ の各ワールド $v$ について、$K$ の $v \Vdash A$ である場合に限り、$K_w$ の $v \Vdash A$ を証明します。
2. $\nvdash_{\mathrm{i}} A$ と $\nvdash_{\mathrm{i}} B$ だとします。ルート $r_1 \nVdash A$ および $r_2 \nVdash B$、パート 1 および @thm:cuho-kripke-complete を持つ有限モデル $K_1$ および $K_2$ を考えます。共通のワールドを持たない 2 つからモデル $K$ を作成し、両方の下に $V(r) = \emptyset$ を持つ新しいルート $r$ を作成します。 $K$ がクリプキ モデルであり、$r \nVdash A \vee B$ であることを証明します。
3. $\nvdash_{\mathrm{i}} A \vee B$ と結論付けます。
:::

::: exercise exr:cuho-unravel {level=3}
$K = (W, \leq, V)$ を有限クリプキ モデルとし、$w \in W$ とします。 $T$ を、$K$ 内の $w_0 = w$ および $w_0 < w_1 < \dots < w_k$ を含む有限シーケンス $(w_0, w_1, \dots, w_k)$ のセットとする。 $T$ を「の最初の部分である」という関係で順序付けし、その最後の世界の変数 $V(w_k)$ をシーケンスに与えます。

1. $T$ が、次数がルート $(w)$ のツリーである有限クリプキ モデルであることを証明します。
2. 最後のワールドが $K$ で $A$ を強制法する場合にのみ、シーケンスが $T$ で $A$ を強制法することを証明します。
3. 有限のカウンターモデルを持つ式には、次数が有限ツリーであるカウンターモデルがあると結論付けます。
:::

::: exercise exr:cuho-glivenko {level=3}
1. $w$ をクリプキ モデルの最大世界とします。これを超える世界はありません。 F2 の評価 $V(w)$ の下で $A$ が真である場合に限り、$w \Vdash A$ を証明します。
2. 有限クリプキ モデルでは、各世界の上に最大世界があることを証明します。
3. グリベンコの定理を証明します: $A$ が古典的なトートロジーであれば、$\vdash_{\mathrm{i}} \neg\neg A$。パート 2 と @thm:cuho-kripke-complete を使用します。
4. $A = \neg\neg p \to p$ および $A = p \vee \neg p$ については、グリベンコの定理の式 $\neg\neg A$ と @prop:cuho-double-negation の変換 $A^{\mathrm{N}}$ を比較します。
:::

::: exercise exr:cuho-linear {level=3}
1. 次数が線形であるすべてのクリプキ モデルのすべてのワールドで $(p \to q) \vee (q \to p)$ が強制法されることを証明します。
2. ワールド $w$ の上に共通のワールドがある場合、クリプキ モデルを指定して呼び出します。 $\neg p \vee \neg\neg p$ が有向モデルのすべてのワールドで強制法されることを証明します。
3. @fig:cuho-kripke のモデルのうち、どれが線形で、どれが有向ですか?
:::

::: exercise exr:cuho-howard1980 {level=4 source=howard1980}
ハワードは対応を一次論理に拡張しました。証明用語に、個別変数 $x$ に対する抽象化 $\lambda x.M$、言語の用語 $t$ に対するアプリケーション $M t$、$\langle t, M \rangle$ と $\operatorname{let} \langle x, y \rangle = M \operatorname{in} N$ を追加します。

1. @def:fnd-eigenvariable の固有変数条件を使用して、$\forall$ および $\exists$ (@def:fnd-forall-rules、@def:fnd-exists-rules) の F2 のルールに一致するこれらの用語の入力ルールを記述します。
2. $\forall$ と $\exists$ という種類の迂回とそのリダクトを与え、リダクトがその種類を保持していることを証明してください。
3. $M t$ のルールでは、用語の種類は用語 $t$ によって異なります。第 7 章の意味で、これにより 1 次論理の型が依存型になる理由を説明してください。
:::

::: exercise exr:cuho-statman1979 {level=4 source=statman1979}
この演習では、$\to$ のみのインハビテーション問題が PSPACE 困難であることを示しています。スタットマンの証明コードはブール式を定量化しました。ここでの削減は、同じ種類のより単純なものです。 $\Phi$ を、各変数が 1 回バインドされ、$\neg$ が変数の前にのみ出現する、閉じた量化されたブール式とします。各変数 $p$ に対して、2 つの原子 $t_p$ および $f_p$ を取得し、部分式 $\varphi$ の出現ごとに、原子 $a_\varphi$ を取得します。 $\Gamma$ に次の数式を含めます。

1. $\varphi$ が $p$ の場合は $t_p \to a_\varphi$、$\varphi$ が $\neg p$ の場合は $f_p \to a_\varphi$。
2. $\varphi = \psi \wedge \chi$ の場合は $a_\psi \to a_\chi \to a_\varphi$、$\varphi = \psi \vee \chi$ の場合は $a_\psi \to a_\varphi$ および $a_\chi \to a_\varphi$。
3. $\varphi = \forall p.\psi$の場合は$(t_p \to a_\psi) \to (f_p \to a_\psi) \to a_\varphi$。
4. $(t_p \to a_\psi) \to a_\varphi$ および $\varphi = \exists p.\psi$ の場合は $(f_p \to a_\psi) \to a_\varphi$。

$\Gamma \vdash_{\mathrm{i}} a_\Phi$ の場合に限り、$\Phi$ が真であることを証明します。 $\varphi$ および正規項の形状 (@lem:cuho-normal-shape) で帰納法を使用し、$\varphi$ より上の各変数の $t_p$ または $f_p$ を含むセット $\Delta$ を使用します。定量化されたブール式の真理は PSPACE 完全であるため、問題は PSPACE 困難であると結論付けます。
:::
