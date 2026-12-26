---
title: 演習
---

::: exercise exr:sysf-derive {level=1}
$\vdash \mathrm{id}\,[\mathrm{Bool}]\,\mathrm{true} : \mathrm{Bool}$ と $\vdash \mathrm{comp} : \forall X.\forall Y.\forall Z.(Y \to Z) \to (X \to Y) \to X \to Z$ の導出を与え、$\mathrm{comp}$ は @sec:sysf-why のようになります。各ステップでルールに名前を付け、`sysf -check` と比較します。
:::

::: exercise exr:sysf-typable {level=1}
各用語について、その種類、またはすべての試行が失敗するルールとその理由を指定します。

1. $\Lambda X.\lambda x{:}X.\lambda f{:}X \to X.f\,(f\,x)$
2. $\lambda x{:}\forall X.X \to X.x\,x$
3. $\Lambda X.\lambda x{:}X.x\,[X]$
:::

::: exercise exr:sysf-bool-ops {level=1}
最初の引数のインスタンスを 1 つ指定して $\mathrm{or} : \mathrm{Bool} \to \mathrm{Bool} \to \mathrm{Bool}$ を記述します。 $\mathrm{or}\,\mathrm{false}\,\mathrm{true}$ を通常の順序で手動で削減し、$\beta$ ステップと $\beta\forall$ ステップをカウントし、`sysf -norm` と比較します。
:::

::: exercise exr:sysf-exp {level=2}
$\mathrm{exp}_1 = \lambda m{:}\mathrm{Nat}.\lambda n{:}\mathrm{Nat}.n\,[\mathrm{Nat}]\,(\mathrm{mul}\,m)\,\overline{1}$ と $\mathrm{exp}_2 = \lambda m{:}\mathrm{Nat}.\lambda n{:}\mathrm{Nat}.\Lambda X.n\,[X \to X]\,(m\,[X])$ とします。

1. 両方ともタイプ $\mathrm{Nat} \to \mathrm{Nat} \to \mathrm{Nat}$ を持ち、$n \ge 1$ のときに $\overline{m}$、$\overline{n}$ を β に等しい項 $\overline{m^n}$ に送信することを示します。 $\mathrm{exp}_2$ は $n = 0$ に何を与えますか?
2. $\overline{2}$、$\overline{3}$、`sysf -norm`の両方の歩数を数えて、その違いを説明してください。
3. 1 つの固定 $A$ に対して $\mathrm{Nat}$ を $N_A$ に置き換えると、単純に型付けされた λ 計算で 2 つのうちどちらを型付けできますか?
:::

::: exercise exr:sysf-sum-swap {level=2}
@sec:sysf-encodings のライブラリで閉じた項 $\mathrm{swap} : \forall A.\forall B.A + B \to B + A$ を書き、その $\mathrm{swap}\,[A]\,[B]\,(\mathrm{inl}\,[A]\,[B]\,a) =_\beta \mathrm{inr}\,[B]\,[A]\,a$ を示します。 $A = \mathrm{Nat}$、$B = \mathrm{Bool}$、$a = \overline{2}$ と `sysf -norm` のケースを確認してください。
:::

::: exercise exr:sysf-two-points {level=2}
$\vdash M : \mathrm{Bool}$ にしましょう。 @thm:sysf-abstraction と、$(u, v)$ と $u\,[B]\,b\,c =_\beta v$ のペアの関係 $R : \mathrm{Bool} \leftrightarrow B$ を使用して、すべての閉じた型 $B$ と、タイプ $B$ の閉じた項 $b$、$c$ の $M\,[B]\,b\,c =_\beta M\,[\mathrm{Bool}]\,\mathrm{true}\,\mathrm{false}\,[B]\,b\,c$ を示します。正規化は使用しないでください。
:::

::: exercise exr:sysf-exists {level=2}
$T = \exists Y.Y \times (Y \to \mathrm{Bool})$ は、非表示状態と 1 つのメソッドを持つオブジェクトのタイプです。

1. $\mathrm{pack} = \Lambda X.\lambda k{:}(\forall Y.Y \times (Y \to \mathrm{Bool}) \to X).k\,[\mathrm{Bool}]\,(\mathrm{pair}\,[\mathrm{Bool}]\,[\mathrm{Bool} \to \mathrm{Bool}]\,\mathrm{true}\,\mathrm{not})$ のタイプが $T$ で、パート 4 が @prop:sysf-connectives であることを示します。
2. メソッドを状態に適用する閉じた項 $\mathrm{run} : T \to \mathrm{Bool}$ を書き、$\mathrm{run}\,\mathrm{pack}$ を `sysf -norm` で簡約します。
3. $\exists$ を削除しても、プログラムが $T$ 型の項から状態を取得できないのはなぜですか?
:::

::: exercise exr:sysf-lean-connectives {level=2 lean=true}
@sec:sysf-logic のスタイルでは、$\vee$ と $\exists$ の述語的定義によってLean `ImpOr (A B : Prop) : Prop` と `ImpEx {α : Type} (P : α → Prop) : Prop` で定義し、`ImpOr A B ↔ A ∨ B` と `ImpEx P ↔ ∃ a, P a` を証明し、証明が公理を使用していないことを `#print axioms` で確認します。
:::

::: lean exr:sysf-lean-connectives
:::

::: exercise exr:sysf-erasure {level=3}
1. $|M[x := N]| = |M|[x := |N|]$ と $|M[X := B]| = |M|$ を表示します。
2. $\beta$ ステップ $M \to_\beta N$ が $|M| \to_\beta |N|$ を与え、$\beta\forall$ ステップが $|M| = |N|$ を与えることを示します。
3. $\beta\forall$ ステップのみを使用するすべてのリダクションが有限であることを示します。
4. $|M|$ が強力に正規化されている場合、$M$ は強力に正規化されていると結論付けます。
:::

::: exercise exr:sysf-numeral-free {level=3}
$\vdash M : \mathrm{Nat}$ とし、$h : B \to C$、$k : B \to B$、$k' : C \to C$、および $b : B$ を、タイプ $B$ の閉じられた $u$ ごとに $h\,(k\,u) =_\beta k'\,(h\,u)$ と閉じた条件とする。 $h\,(M\,[B]\,k\,b) =_\beta M\,[C]\,k'\,(h\,b)$ を表示します。これは $M = \overline{n}$ では何を意味し、$M = \Lambda X.\lambda f{:}X \to X.f$ では何を意味しますか?
:::

::: exercise exr:sysf-identity-extension {level=3}
正規化なしで、タイプ $\mathrm{Bool}$ のすべての終了項 $b$ について $(b, b\,[\mathrm{Bool}]\,\mathrm{true}\,\mathrm{false}) \in [\![\mathrm{Bool}]\!]$ を示します。 $b$ には @thm:sysf-abstraction を使用し、指定された $R : B \leftrightarrow C$ および $(u, u'), (v, v') \in R$ には、$(x, y)$ と $(x, y\,[C]\,u'\,v') \in R$ のペアのリレーション $R'' : B \leftrightarrow \mathrm{Bool}$ を使用します。
:::

::: exercise exr:sysf-filter {level=3}
$\forall X.(X \to \mathrm{Bool}) \to \mathrm{List}\,X \to \mathrm{List}\,X$ 型の自由定理を @prop:sysf-map の形式で述べて証明します。このタイプの用語 $s$、クローズされた $f : B \to C$ および $p : C \to \mathrm{Bool}$、および標準リスト $l$ および $l'$ については、$\mathrm{map}\,[B]\,[C]\,f\,(s\,[B]\,(\lambda u{:}B.p\,(f\,u))\,l)$ を $s\,[C]\,p\,l'$ に関連付けます。リストをフィルタリングする関数についてはどう言えますか?
:::

::: exercise exr:sysf-wadler1989 {level=4 source=wadler1989b}
$\vdash m : \forall X.\forall Y.(X \to Y) \to \mathrm{List}\,X \to \mathrm{List}\,Y$、$f : B \to C$を閉じ、$l = [b_1, \dots, b_n]_B$とします。それを見せてください
$$ m\,[B]\,[C]\,f\,l\,[\mathrm{List}\,C]\,(\mathrm{cons}\,[C])\,(\mathrm{nil}\,[C]) =_\beta \mathrm{map}\,[B]\,[C]\,f\,(m\,[B]\,[B]\,(\lambda x{:}B.x)\,l). $$
したがって、$\mathrm{map}$ タイプの項は、再構築まで、恒等関数の処理によって固定されます。 @thm:sysf-abstraction と $X$ を $B$ の β 等価に送信し、$Y$ を $f$ のグラフに送信して使用します。
:::

::: exercise exr:sysf-reynolds1984 {level=4 source=reynolds1984}
$D$ を少なくとも 2 つの要素を含むセットとし、セット $S$ を $F(S) = (S \to D) \to D$ とします。ここで、$S \to D$ はすべての関数のセットです。 $g \colon S \to S'$ の場合は $F(g)(\varphi) = \lambda q.\varphi(q \circ g)$ にします。

1. $F$ が $\mathsf{Set}$ から $\mathsf{Set}$ への関手であることを示します。
2. $F$ 代数は、関数 $\mathrm{in} \colon F(T) \to T$ を持つ集合 $T$ であり、各代数 $(S, a)$ に対して、$h \circ \mathrm{in} = a \circ F(h)$ を持つ $h \colon T \to S$ が 1 つだけ存在する場合、初期値となります。 $\mathrm{in}$ が全単射であることを示します。
3. カントールの定理により、どの集合 $S$ に対しても $F(S)$ から $S$ への注入は存在しないことを示します。
4. モデルを @thm:sysf-reynolds とし、$D$ を $\mathrm{Bool}$ の集合とします。証明の難しいステップでは、タイプ $\forall X.(F(X) \to X) \to X$ のセットから初期 $F$ 代数を構築します。与えられたとおりにこのステップを実行し、証明を完了します。
:::
