---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:tstr-ways
1. 条件 1 は、すべての閉じた項が正規化されることを示し、条件 2 と 3 では、ペアノ算術がチェックできる証明によって $\mathrm{Con}_T$ が得られます。 $T$ が条件 1 を証明した場合、@prop:tstr-second-incompleteness に対して $\mathrm{Con}_T$ が証明されます。したがって、$S$ は $T$ よりも優れていることを証明する必要があります。
2. はい、$S$ がペアノ算術を解釈する場合は可能です。文 $\neg\mathrm{Con}_T$ は派生が存在することを示しています。ペアノ算術は、この文が真である場合、$S$ がそれを証明し、$S$ が $\mathrm{Con}_T$ を証明することを証明します。したがって、$\neg\mathrm{Con}_T$ によって $S$ が矛盾し、つまり $\mathrm{Con}_S \to \mathrm{Con}_T$ になることが証明されます。
:::

::: answer chk:tstr-canonicity
1. 頭部 $h$ の場合: 公理が存在しないため、公理ではありません。公理を使用すると、$h$ はルールのない定数になる可能性があり、この項は正規です。
2. はい。 1 つの β ステップでは数値 $\underline{3}$ が得られ、`tstr -canon` は `numeral 3` を出力します。リカーサーの大前提と同様に、公理はルールがその値を必要とする場合にのみ計算を停止します。
:::

::: answer chk:tstr-set-model
1. 各命題には値 $\emptyset$ または $\{\emptyset\}$ があり、最大で 1 つのメンバーを含むセットになります。その証拠の 2 つはこのセットのメンバーであるため、同じメンバー $\emptyset$ です。
2. $n = 1$。 $k = 1$ の場合、条件は $0 \ge 0$ と $1$ が $n$ を除算するため、それぞれの $n$ が機能します。 1 つの要素上に 1 つの関数、ID、および $f^0 = f^1$ があります。
:::

::: answer chk:tstr-strength
1. コンストラクター `PSet.mk` は、型 `α : Type 0` を引数として受け取ります。型 `α : Type 0` は `Type 1` の項であり、帰納型はその引数の型を保持するユニバース内に存在する必要があります。したがって、`PSet.{0}` とその商 `ZFSet.{0}` は `Type 1` に存在します。
2. $n = 3$ を使用したパート 1 では、$\mathsf{ZFC}_2$ で $\mathrm{CIC}_3$ のモデルを構築するため、アクセスできない 2 つの $\kappa_0 < \kappa_1$ を使用します。
:::

::: answer chk:tstr-weak
1. $\mathrm{sup}$ のインデックスは、タイプの範囲にわたる必要があります。 $\mathrm{Type} : \mathrm{Type}$ には一貫性がないため、すべての型のコレクションは型ではありません。そのため、$A$ は $U$ の小さな型にまたがります。この場合、$V$ は型ですが、$U$ にはありません。
2. 等しい条件には 2 つの部分があります。各 $f\,a$ が一部の $g\,b$ に等しいことと、各 $g\,b$ が一部の $f\,a$ に等しいことです。 $a : \bot$ と $b : \bot$ はありません。そのため、確認するケースがなくても両方の部品が保持されます。
:::

::: answer chk:tstr-link-f3
1. F3では$\alpha < \beta$に対して$V_\alpha \subseteq V_\beta$なので、下位ステージのセットが各上位ステージのメンバーとなります。Leanでは各項に 1 つの型があるため、タイプ `A : Type 0` は `Type 1` の項ではありません。マップ `ULift` は、そのコピーを `Type 1` に作成します。
2. はい。記載されている @prop:tstr-lean-zfc により、3 つのユニバースを持つLeanは、$\mathsf{ZFC}_1$ のエンコードによって $\mathrm{Con}_{\mathsf{ZFC}_1}$ を証明し、エンコードにはLeanの 3 つを超える公理は必要ありません。Leanの宇宙は、アクセスできないものの代わりになります。
:::

## ソリューション

::: solution exr:tstr-two-sets
$X$ に関数 $f$ をリスト $f(0)\,f(1)$ として記述します。次に、$[\![o \to o]\!]$ には、定数 $0$、スワップ、アイデンティティ、定数 $1$ の 4 つのメンバー $00$、$10$、$01$、および $11$ があります。 $[\![o \times o]\!]$ セットには、$(0, 0)$、$(0, 1)$、$(1, 0)$、$(1, 1)$ の 4 つのペアがあります。続いて$|[\![(o \to o) \times o]\!]| = 4 \cdot 2 = 8$。セット $[\![o + o]\!]$ には、$\mathrm{inl}\,0$、$\mathrm{inl}\,1$、$\mathrm{inr}\,0$、$\mathrm{inr}\,1$ の 4 つのメンバーが含まれるため、$|[\![o \to o + o]\!]| = 4^2 = 16$ になります。
:::

::: solution exr:tstr-stuck-double
コマンド `tstr -canon 'double (choice Nat (Nonempty.intro Nat 1))'` は出力します。

```text
1  δ double, β, δ Nat.add, β, β  ⇒  Nat.rec.{1} (λ(_ : Nat). Nat) (choice Nat (Nonempty.intro Nat 1)) (λ(k : Nat). λ(ih : Nat). Nat.succ ih) (choice Nat (Nonempty.intro Nat 1))
stuck after 0 succ: choice blocks the reduction
```

ラウンド 1 が停止し、`Nat.succ` はカウントされません。用語 `double n` は `Nat.add n n` に展開され、`Nat.add` は 2 番目の引数で再帰されます。ここで、第 2 引数は `Nat.rec` の大前提である `choice Nat (Nonempty.intro Nat 1)` であり、その先頭は公理 `choice` です。 @sec:tstr-canonicity の `Nat.add (choice Nat p) 1` では、大前提として数字 $1$ があり、停止前に `Nat.succ` が 1 つ与えられます。
:::

::: solution exr:tstr-stronger
$\mathsf{PA}_2$ はペアノ算術よりも強力です。第 6 章の @fig:girsn-strength が示すように、ペアノ算術は、システム T のすべての項の正規化が $\mathrm{Con}_{\mathsf{PA}}$ を意味することを証明します。 Tait のこの正規化の証明 (@exr:stlc-tait1967) では、すべての型 $A$ のセット $\mathrm{Red}_A$ を一度に使用します。これを理解すると、1 セットのペアとして $\mathsf{PA}_2$ が得られます。したがって、$\mathsf{PA}_2$ は $\mathrm{Con}_{\mathsf{PA}}$ を証明します。

$\mathsf{ZFC}_1$はZFCより強いです。 @thm:cum-inaccessible-model により、$V_\kappa$ はアクセスできない $\kappa$ の ZFC モデルであるため、$\mathsf{ZFC}_1$ は $\mathrm{Con}_{\mathsf{ZFC}}$ を証明します。

Leanは @prop:tstr-lean-zfc によって ZFC よりも強いと述べられています。

$\mathrm{CIC}_3$ は、中間と TTDA が除外され、Werner の定理 20 によって $\mathsf{ZFC}_1$ を $n = 1$ でエンコードします。これは Werner が予想していることなので、少なくとも $\mathsf{ZFC}_1$ と同じくらい強力になります。カルネイロは、$\mathrm{CIC}_3$ の $\mathrm{Con}_{\mathsf{ZFC}_1}$ の証拠としてエンコードを読み取り、この主張により、$\mathrm{CIC}_3$ は [@carneiro2019] より強力になります。パート 1 の $n = 3$ は上から境界を付けます。$\mathsf{ZFC}_2$ であれば一貫性があります。
:::

::: solution exr:tstr-count-functionals
$|[\![(o \to o) \to o]\!]| = 2^4 = 16$ と $|[\![(o \to o) \to o \to o]\!]| = 4^4 = 256$、`tstr -card '(o->o)->o'` と `tstr -card '(o->o)->o->o'` が印刷します。 $N$ 型の閉じた項は、@thm:tstr-set-model による正規形の値を持ちます。 @lem:stlc-closed-normal の通常の形式は数値 $\overline{n}$ または $\lambda f{:}o \to o.f$ で、最後の値は $f \mapsto f$ または $\overline{1}$ になります。 $\overline{n}$ の値は $f \mapsto f^n$ で、これは @sec:tstr-set-model のテーブルの行 $n$ です。このテーブルには、$0$ の行、奇数の行、$2$ の偶数の行という 3 つの異なる行があります。したがって、256 のメンバーのうち 3 つはクローズドタームの値です。
:::

::: solution exr:tstr-canonicity-bool
$t : \mathrm{Bool}$ を閉じます。 @thm:cic-sn と @thm:cic-subject-reduction により、$t$ は閉じた正規項 $t' : \mathrm{Bool}$ に減少します。 @thm:tstr-canonicity の証明の形状補題により、$t'$ は引数に適用される `Bool` のコンストラクターです。コンストラクター $\mathrm{Bool.true}$ および $\mathrm{Bool.false}$ は引数を取らないため、$t'$ と $t \equiv t'$ はその 1 つです。 2 つのコンストラクターは異なる正規形式であるため、@thm:cic-confluence では定義的には等しくなく、$t$ はそれらの一方と正確に等しくなります。
:::

::: solution exr:tstr-propext-model
この型は命題への Π 型であるため、@sec:tstr-set-model を読み取ると、すべての $a, b \in \{\emptyset, \{\emptyset\}\}$ に対して $[\![(a \leftrightarrow b) \to a = b]\!]$ が空でない場合、その値は正確に $\{\emptyset\}$ になります。この内部型も命題への Π 型であり、$[\![a \leftrightarrow b]\!]$ が空であるか、$[\![a = b]\!]$ が空でない場合、値は $\{\emptyset\}$ になります。 $[\![a \leftrightarrow b]\!]$ が空でない場合、$a$ と $b$ は両方とも空であるか、両方とも空ではないため、$a = b$ と $[\![a = b]\!] = \{\emptyset\}$ になります。したがって、各内部型の値は $\{\emptyset\}$ であり、型も `propext` になります。

2 番目のタイプの場合は、$a \in \{\emptyset, \{\emptyset\}\}$ を選択します。ここでは$[\![\mathrm{True}]\!] = \{\emptyset\}$と$[\![\mathrm{False}]\!] = \emptyset$です。 $a = \{\emptyset\}$ の場合は $[\![a = \mathrm{True}]\!] = \{\emptyset\}$ となり、論理和の左側にはメンバーが含まれます。 $a = \emptyset$の場合は右側に1つあります。したがって、各 $a$ の論理和は空ではなく、Π 型の値は $\{\emptyset\}$ になります。モデルの証明は 2 つのケースに分かれますが、ZFC の古典的なロジックではこれが可能です。
:::

::: solution exr:tstr-uip-model
UIP は、すべての $A$、すべての $a, b : A$、およびすべての $p, q : \mathrm{Id}_A(a, b)$ について、タイプ $\mathrm{Id}(p, q)$ にメンバーがあると述べています。モデルでは、$p$ と $q$ は $[\![\mathrm{Id}_A(a, b)]\!] \subseteq \{\emptyset\}$ のメンバーであるため、$p = q = \emptyset$ と $[\![\mathrm{Id}(p, q)]\!] = \{\emptyset\}$ になります。積の各要素にはメンバーがあるため、積にも 1 つあります。 ID タイプの規則は次のとおりです。$\mathrm{refl}_a$ には値 $\emptyset$ があり、J には $\mathrm{Id}_A(a, b)$ のメンバーでのみ値が必要です。ここで、$a = b$ と証明は $\emptyset$ ($\mathrm{refl}_a$ の値) です。したがって、J は $\mathrm{refl}$ で引数の値を受け取ります。

UIP の否定は、UIP から $\bot$ への Π 型です。 UIP の値は空ではなく、$[\![\bot]\!] = \emptyset$ であるため、否定は値 $\emptyset$ を持ち、このタイプの終了項はありません。 @thm:idty-hofmann-streicherでは、UIPも証拠を持っていません。したがって、UIP はルールから独立しています。UIP もその否定も証明できません。理論には、Leanのように UIP が追加される場合もあれば、第 11 章の一価性など、それに矛盾する原則が追加される場合もあります。
:::

::: solution exr:tstr-separate-k3
$k = 3$ の場合、条件は $m \ge 2$ であり、$1$、$2$、$3$ が $n - m$ を除算すること、つまり、$6$ が $n - m$ を除算することです。 $m < n \le 10$ の場合、ペアは $(2, 8)$、$(3, 9)$、$(4, 10)$ になります。サイクル $f : 0 \mapsto 1 \mapsto 2 \mapsto 0$ の場合、$f^3$ が ID であるため、$f^8 = f^2$ になります。 $g(x) = \min(x + 1, 2)$ の場合、$g^2$ は各ポイントを $2$ に送信し、$g^8$ も同様に送信します。命題にあるように、どちらの場合も $f^2 = f^8$ です。
:::

::: solution exr:tstr-existence
@thm:cic-sn により、$p$ は同じ型の閉じた正規項に縮小されます。 @thm:tstr-canonicity の証明の形状補題により、$m : \mathrm{Nat}$ と $q : \mathrm{Nat.add}\,m\,m = \underline{6}$ を組み合わせた $\mathrm{Exists.intro}\,m\,q$ になります。 $m$ という用語は閉じていて通常であるため、数字 $\underline{j}$ になります。証明 $q$ は、タイプ `Eq` の閉じた正規項であるため、$\mathrm{Eq.refl}$ となり、そのタイプは $\mathrm{Nat.add}\,\underline{j}\,\underline{j} \equiv \underline{6}$ を強制法します。正規性により、これは $j = 3$ にのみ当てはまります。したがって、プログラムは $p$ を正規化し、`Exists.intro` の最初の引数 ($\underline{3}$) を読み取ります。

プログラムは微積分の外側で実行されます。`Exists` の再帰関数は `Prop` にのみ消去されるため、微積分の項は $m$ を抽出しません。 `Classical.choice` を使用すると、$p$ の通常形式は、@prop:tstr-choice-breaks-canonicity のように、公理でスタックする可能性があります。つまり、大前提の先頭に公理がある再帰関数です。その場合、それは $\mathrm{Exists.intro}\,m\,q$ ではなく、プログラムには読み取る目撃者がいません。
:::

::: solution exr:tstr-sound-compute
テスト `TestSound` は、$k = 1, 2, 3$ を使用して `tstr.Terms` の各項に対して `Sound` を実行し、各項とその正規形が各環境で等しい値を持つことを確認します。コマンド `tstr -k 2 -sound` は @sec:tstr-set-model のテーブルを出力し、`go test ./F7/tstr/` が渡します。

$k = 2$ では、項 `2` と `mult 2 2` の正規形は $\overline{2}$ と $\overline{4}$ となり、それぞれ異なりますが、同じ値が得られます。この命題は、$m = 2 \ge k - 1 = 1$、$1$、$2$ が $n - m = 2$ を割ることを予測します。関数 `Predicted(2, 2, 4)` は true を返し、`tstr -k 2 -table 5` のテーブル内の $2$ と $4$ の行は等しいです。ルールの予測どおり、用語 `2 2 2` からの $(2, 16)$ と $(4, 16)$ のペアも同じ値を取得します。テスト `TestPredicted` は、$k \le 3$、$m \le 14$、および $n \le 16$ の計算値に対してルールをチェックします。
:::

::: solution exr:tstr-lean-zfset
2 つのコマンドは出力します。

```text
ZFSet.{u} : Type (u + 1)
Cardinal.IsInaccessible.univ : Cardinal.univ.{u_1, u_2}.IsInaccessible
```

したがって、`ZFSet.{u}` は、`PSet.mk` がブランチとして受け取るタイプ `α : Type u` の 1 つ上のユニバースである `Type (u + 1)` に存在します。定理によれば、`Cardinal.univ.{u_1, u_2}` にはアクセスできません。この枢機卿は、より高い宇宙に持ち上げられた `Cardinal.{u_1}` の枢機卿です。証明では、レベル 0 と 1、および `Cardinal.mk_cardinal` の定理を使用します。

```lean
import Mathlib

example : Type 1 := ZFSet.{0}

example : Cardinal.IsInaccessible Cardinal.univ.{0, 1} :=
  Cardinal.IsInaccessible.univ

example : Cardinal.mk Cardinal.{0} = Cardinal.univ.{0, 1} :=
  Cardinal.mk_cardinal
```

Mathlib を使用した Lean 4.36.0 では、3 つの例を受け入れます。セットモデルでは、`Type 0`は$V_{\kappa_0}$、`Type 0`の基数は$\kappa_0$以下の基数となります。したがって、`Cardinal.univ.{0, 1}` は、`Type 1` のメンバーである @fig:tstr-universes の $\kappa_0$ として読み取られ、Lean はアクセスできないことを証明します。
:::

::: solution exr:tstr-system-t
$u$ を $\mathbb{N}$ 型の閉じた正規項とし、アプリケーションではなく $h$ で $u = h\,a_1 \cdots a_k$ を書きます。 $u$ が閉じているため、先頭の $h$ は変数ではありません。 $h$ が λ の場合、$k = 0$ は矢印タイプを与え、$k > 0$ は β-redex を与えます。 $h = R_A$ の場合、そのすべての引数が存在し、最後の引数 $a_3$ は、$u$ より小さい、タイプ $\mathbb{N}$ の閉じた正規項です。サイズの帰納法により、それは $0$ または $S\,n$ であるため、通常とは逆に、$R_A$ のステップが $u$ に適用されます。したがって、$h$ は、$k = 0$ または $S$ を伴う $0$ であり、$k = 1$ および $a_1$ は $\mathbb{N}$ 型の閉じた正規項です。帰納法により、$u$ は数字になります。

システム T の各型付き項は @exr:stlc-tait1967 によって強力に正規化されており、リダクションによって型と閉鎖性が維持されます。したがって、$\mathbb{N}$ 型の各閉じた項は数値になります。 System T の Confluence により、数字がユニークになります。

$t$ には有限の多くの型があり、これらの型の集合 $\mathrm{Red}_A$ は固定式で与えられるため、1 つの閉じた項 $t$ に対して、ペアノ算術は $t$ の各部分項の約定可能性を証明します。したがって、$t$ が数値になることが証明されます。これがすべての終了した用語に対して一度に証明されたとします。次に、$i$ を $t_i\,\underline{i}$ の数値より 1 つ大きい値に送信する関数 $d$ ($t_i$ は、コード $i$ を持つタイプ $\mathbb{N} \to \mathbb{N}$ の閉項です) は証明可能です。 @thm:indt-system-t-pa によって、一部の $t_j$ は $d$ を定義し、$d(j)$ は $t_j\,\underline{j}$ の 1 つ大きい数字になります。
:::

::: solution exr:tstr-set-model-sums
$[\![A \times B]\!] = [\![A]\!] \times [\![B]\!]$ と $[\![A + B]\!] = (\{0\} \times [\![A]\!]) \cup (\{1\} \times [\![B]\!])$ を読み取ります。値は $[\![\langle M, N \rangle]\!]\rho = ([\![M]\!]\rho, [\![N]\!]\rho)$ で、$[\![\mathrm{fst}\,M]\!]\rho$ および $[\![\mathrm{snd}\,M]\!]\rho$ は、$[\![M]\!]\rho$、$[\![\mathrm{inl}\,M]\!]\rho = (0, [\![M]\!]\rho)$、および $[\![\mathrm{inr}\,M]\!]\rho = (1, [\![M]\!]\rho)$ の 1 番目と 2 番目のコンポーネントです。 $\mathrm{case}\,M\,\mathrm{of}\,\mathrm{inl}\,x \Rightarrow N_1 \mid \mathrm{inr}\,y \Rightarrow N_2$ の場合、値は $[\![M]\!]\rho = (0, a)$ の場合は $[\![N_1]\!]\rho[x \mapsto a]$、$[\![M]\!]\rho = (1, b)$ の場合は $[\![N_2]\!]\rho[y \mapsto b]$ です。

パート 1 は同じ帰納法によって拡張されます。各新しい用語は、その型のセット内にその値を持ちます。置換補題は帰納法によっても拡張されます。新しい形式では、両側で各部分の値に同じ演算が適用され、バインドされた変数 $x$ と $y$ が λ として扱われる場合があります。この場合、β ルールが適用されます。$[\![\mathrm{fst}\,\langle M, N \rangle]\!]\rho$ は $([\![M]\!]\rho, [\![N]\!]\rho)$ の最初のコンポーネントであり、$[\![M]\!]\rho$ であり、$\mathrm{snd}$ についても同様です。 $\mathrm{inl}\,M$ の場合、値は $[\![N_1]\!]\rho[x \mapsto [\![M]\!]\rho]$ で、置換補題により $[\![N_1[x := M]]\!]\rho$ になります。 $\mathrm{inr}\,M$の場合も同様です。定理の証明のように、項内のステップでは値が保持されます。
:::

::: solution exr:tstr-em-model
$p \in \{\emptyset, \{\emptyset\}\}$ を取得してください。 $p = \{\emptyset\}$ の場合、$p \vee \neg p$ の左側にはメンバー $\emptyset$ があります。 $p = \emptyset$ の場合、$\neg p$ は空集合 $[\![p]\!]$ に対する命題への Π 型 $p \to \bot$ であるため、その値は $\{\emptyset\}$ となり、右側にはメンバーがあります。したがって、$p \vee \neg p$ は各 $p$ に対して空ではなく、Π 型の値は $\{\emptyset\}$ になります。

これはディアコネスクの定理と一致します。 @thm:lkern-diaconescu、`propext`、`Classical.choice` と関数拡張性により、排除された中間であることが証明されます。最初の 2 つは、@prop:tstr-axioms-sound によるモデル内で保持され、関数は集合関数として読み込まれるため、関数拡張性が保持されます。公理の健全なモデルは、除外された中間値も検証する必要があります。直接証明では、ZFC の古典論理である $p$ の場合分けを使用します。
:::

::: solution exr:tstr-quot-stuck
動機 `fun _ _ => Nat` が定数であり、閉じているため、この項のタイプは `Nat` です。 `Eq.rec` の ι ステップは、`Eq.refl` に減らすために大前提 `h` を必要とします。 `h` の先頭は `Quot.sound` であり、約定の規則がない公理であるため、`h` は `Eq.refl` に約定されません。 Lean は、2 つのインデックスが定義的に等しい場合、つまり `Quot.mk r true ≡ Quot.mk r false` の場合にも ι ステップを受け入れます。 `Quot.mk` には約定規則がないため、これら 2 つの項は ​​`true ≡ false` の場合にのみ等しくなります。これらは `Bool` の異なるコンストラクターであるため、@thm:cic-confluence のパート 1 とは異なります。したがって、この用語は先頭に `Eq.rec` が付いており、@prop:tstr-choice-breaks-canonicity の証明のように、数字との共通の縮約がありません。

Lean 4.36.0 では、`q` という名前の用語を使用すると、`#reduce q` は `h ▸ 5` を出力し、`#print axioms q` は `[Quot.sound]` をリストします。 `q = 5` の証明 `rfl` は型の不一致により失敗し、`decide` は `q.beq 5` でスタックします。 @sec:tstr-canonicity と同様に、この命題は依然として真実です。

```lean
def r : Bool → Bool → Prop := fun _ _ => True

theorem h : Quot.mk r true = Quot.mk r false := Quot.sound trivial

def q : Nat := @Eq.rec (Quot r) (Quot.mk r true) (fun _ _ => Nat) 5 (Quot.mk r false) h

example : q = 5 := by simp [q]
```
:::

::: solution exr:tstr-infinite-faithful
$x_0, x_1, x_2, \ldots$ を、$X$ が無限であるため存在する $X$ の異なるメンバーとする。各 $i$ を $f(x_i) = x_{i+1}$、他のメンバーを $f(x) = x$ とします。次に、$f^m(x_0) = x_m$ と $f^n(x_0) = x_n$、そして $m \ne n$ の場合は $x_m \ne x_n$ です。したがって、$f \mapsto f^m$ と $f \mapsto f^n$ の値は $f$ で異なります。

タイプ $N$ の 2 つの閉じた項が βη に等しい場合、それらは $X$ から @thm:tstr-set-model までのそれぞれについて同じ値を持ちます。逆の場合、@lem:stlc-closed-normal により、タイプ $N$ の各閉じた項は数値 $\overline{n}$ または $\lambda f{:}o \to o.f$ と β に等しく、最後の項は $\overline{1}$ の η リダクションになります。したがって、各項は βη で数値と等しくなります。 2 つの項が $\overline{m}$ および $\overline{n}$ と $m < n$ に等しい βη であるとします。 $k = m + 2$ メンバーのセット、$m < k - 1$ では、@prop:tstr-finite-model によって 2 つの値が異なります。したがって、各有限 $X$ にわたって同じ値を持つ項は βη に等しいです。
:::

::: solution exr:tstr-werner1997
$x$ の再帰によって $x \approx y$ を定義し、その内部で $y$ の再帰によって定義します。 $x = \mathrm{sup}\,A\,f$ および $y = \mathrm{sup}\,B\,g$ の場合、
$$ x \approx y \;:=\; (\forall a{:}A.\ \exists b{:}B.\ f\,a \approx g\,b) \wedge (\forall b{:}B.\ \exists a{:}A.\ f\,a \approx g\,b) , \qquad z \in \mathrm{sup}\,B\,g \;:=\; \exists b{:}B.\ z \approx g\,b . $$
$x$ の帰納法による反射性: $a$ ごとに、帰納法仮説によって $b = a$ および $f\,a \approx f\,a$ を取得します。すべての $y$ に対する $x$ の帰納法による対称性: $x$ と $y$ を交換した定義は、その 2 つの部分を交換し、帰納法仮説により $f\,a \approx g\,b$ が $g\,b \approx f\,a$ に変わります。すべての $y$ および $z$ に対する $x$ の帰納法による推移性: $x \approx y$、$y \approx z$、および $z = \mathrm{sup}\,C\,h$ とします。 $a : A$ の場合、$f\,a \approx g\,b$ を伴う $b$ があり、次に $g\,b \approx h\,c$ を伴う $c$ があるため、$f\,a$ の帰納法仮説による $f\,a \approx h\,c$ になります。他の部分も同様です。推移性と対称性により、$z \approx z'$ と $z \in y$ は $z' \in y$ になります。

拡張性: $x = \mathrm{sup}\,A\,f$ および $y = \mathrm{sup}\,B\,g$ を含むすべての $z$ を $z \in x \leftrightarrow z \in y$ にします。 $a : A$、反射性による $f\,a \in x$、つまり $f\,a \in y$ の場合、$f\,a \approx g\,b$ を使用すると $b$ になります。他の部分は同じなので、$x \approx y$です。空のセットは $\mathrm{sup}\,\bot\,e$ で、$e$ は空の型からの関数であり、$z \in \mathrm{sup}\,\bot\,e$ は $\bot$ のメンバーを要求するため、決して成立しません。 $x$ と $y$ をペアリングするには、$p = \mathrm{sup}\,\mathrm{Bool}\,g$ を $g\,\mathrm{true} = x$ と $g\,\mathrm{false} = y$ にします。次に、$z \in p$ は、$z \approx x$ または $z \approx y$ のときに正確に当てはまります。
:::

::: solution exr:tstr-aczel1978
$x = \mathrm{sup}\,A\,f$ の後継 $s(x)$ を $\mathrm{sup}\,(A + 1)\,f'$ として定義し、$f'\,(\mathrm{inl}\,a) = f\,a$ と $f'\,(\mathrm{inr}\,\ast) = x$ を定義します。そのメンバーは $x$ と $x$ 自体のメンバーであるため、$s(x) = x \cup \{x\}$ になります。等しいセットには等しい後続があります。$x \approx y$ と $y = \mathrm{sup}\,B\,g$ の場合、$s(x)$ の各ブランチ $\mathrm{inl}\,a$ は、$x \approx y$ によって $s(y)$ のブランチ $\mathrm{inl}\,b$ に一致し、ブランチ $\mathrm{inr}\,\ast$ は、$x \approx y$ 以降、$\mathrm{inr}\,\ast$ に一致します。他の方向も同様です。次に、`Nat` の $V$ への再帰によって、$\mathrm{en}\,0 = \mathrm{sup}\,\bot\,e$ と $\mathrm{en}\,(n + 1) = s(\mathrm{en}\,n)$ になります。

$\emptyset \in \omega$ の場合、再帰性により $0$: $\emptyset \approx \mathrm{en}\,0$ の分岐を取得します。 $x \in \omega$、つまり $n$ の場合は $x \approx \mathrm{en}\,n$ とします。次に、$s(x) \approx s(\mathrm{en}\,n) = \mathrm{en}\,(n + 1)$、つまり $n + 1$ のブランチによる $s(x) \in \omega$ です。

$\mathrm{sup}$ は分岐のタイプとして $U$ のタイプを取るため、証明では $\omega$ の定義で $\mathrm{Nat} : U$ を使用します。また、空のセットには $\bot : U$ を使用し、その $U$ は後続の $A + 1$ の下で閉じられます。
:::
