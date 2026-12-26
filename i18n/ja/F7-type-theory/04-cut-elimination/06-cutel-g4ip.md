---
title: ループのない微積分
---

LJ での検索は永久に実行でき、@prop:cutel-decidable の証明は $s \cdot 2^s$ として増加する境界でのみ停止します。このセクションでは、Hudelmaier [@hudelmaier1993] によっても発見された Dyckhoff [@dyckhoff1992] の微積分 G4ip を示します。この計算では、すべての前提が結論よりも小さくなります。その検索はシーケンスごとに停止し、境界やループのチェックは行われません。

## LJ がループする場所

パースの法則の中核となる後続の $(p \to q) \to p \Rightarrow p$ を考えてみましょう。これは公理ではなく、適用される唯一のルールは、$(p \to q) \to p$ に対する $\mathrm{L}{\to}$ です。右の前提 $p \Rightarrow p$ は公理であり、左の前提は
$$ (p \to q) \to p \Rightarrow p \to q. $$
これには 2 つのルールが適用されます。ルール $\mathrm{R}{\to}$ は $(p \to q) \to p, p \Rightarrow q$ を与え、その上で $\mathrm{L}{\to}$ は左前提 $(p \to q) \to p, p \Rightarrow p \to q$ を与え、そして $\mathrm{R}{\to}$ は再び $p$ のもう 1 つのコピーを含む同じシーケンスを与えます。ルール $\mathrm{L}{\to}$ は、その左の前提としてシーケンス自体を与えます。 @fig:cutel-loop は両方を引きます。最初に $\mathrm{L}{\to}$ を試行する検索は返されず、最初に $\mathrm{R}{\to}$ を試行する検索では、シーケンスがますます長くなります。どちらの場合も、原因は主公式を維持する $\mathrm{L}{\to}$ の左の前提です。

::: figure fig:cutel-loop {fig=f7-cutel-loop width=1.0}
左は、LJ で $(p \to q) \to p \Rightarrow p$ を下から上に検索します。 $(p \to q) \to p \Rightarrow p \to q$ 上の $\mathrm{L}{\to}$ の左側の前提は、矢印で示されている同じシーケンスであり、$\mathrm{R}{\to}$ は $p$ のコピーを終わりなく追加します。そうです、G4ip で同じシーケンスを検索します。ルール $\mathrm{L}{\to}{\to}$ は、$(p \to q) \to p$ を $q \to p$ に置き換えます。3 回続いた後、ルールは $q \to p, p \Rightarrow q$ に適用されないため、検索は導出されずに停止します。
:::

解決策は、$A \to E$ の $\mathrm{L}{\to}$ が適用される前に $A$ の内部を調べ、$A$ の形式ごとに異なるルールを使用することです。

::: definition def:cutel-g4ip (G4ip)
微積分 G4ip には、公理 $\mathrm{L}{\bot}$、正しい規則、および LJ (@def:cutel-lj) の規則 $\mathrm{L}{\wedge}$ および $\mathrm{L}{\vee}$ があります。 $\mathrm{L}{\to}$ の代わりに、含意の左側にある式の形式による 4 つのルールがあります。ここで、$p$ はアトムです。
$$ \dfrac{\Gamma, p, E \Rightarrow C}{\Gamma, p, p \to E \Rightarrow C}\ \mathrm{L}0{\to} \qquad \dfrac{\Gamma, A \to (B \to E) \Rightarrow C}{\Gamma, (A \wedge B) \to E \Rightarrow C}\ \mathrm{L}{\wedge}{\to} $$
$$ \dfrac{\Gamma, A \to E, B \to E \Rightarrow C}{\Gamma, (A \vee B) \to E \Rightarrow C}\ \mathrm{L}{\vee}{\to} \qquad \dfrac{\Gamma, B \to E \Rightarrow A \to B \qquad \Gamma, E \Rightarrow C}{\Gamma, (A \to B) \to E \Rightarrow C}\ \mathrm{L}{\to}{\to} $$
:::

::: lean def:cutel-g4ip
:::

微積分 G4ip は **縮約のない逐次微積分**です。ルールの前提には再び主公式が存在しないため、どのルールにも隠れた縮約はありません。数式 $\bot \to E$ にはルールがありません。 $\top$ に相当し、使用せずに左側に残ります。 4 つのルールはそれぞれ健全です。各前提の新しい左式は、LJ の結論の左側に従うため、結論は前提に従うことになります。 $\mathrm{L}0{\to}$ では、アトム $p$ と $p \to E$ は $E$ を与えます。 $\mathrm{L}{\wedge}{\to}$ および $\mathrm{L}{\vee}{\to}$ では、新しい式が古い式に続きます。 $\mathrm{L}{\to}{\to}$ では、$(A \to B) \to E$ から式 $B \to E$ が続き、$A \to B$ がそこから続く場合は、$E$ も続きます。

ルール $\mathrm{L}{\to}{\to}$ はループを削除するルールです。それは次のようになります: $(A \to B) \to E$ を使用するには、$A \to B$ を証明しますが、$(A \to B) \to E$ の代わりに弱い $B \to E$ を使用します。 $(A \to B) \to E$ という仮定は、$A$ が手元にある場合のみ $A \to B$ の証明に役立ち、その後、$A \to B$ は $B$ と同じであるため、$B \to E$ も同じ作業を行うため、これで十分です。

## 検索が停止します

各式に重みを付けます。
$$ \begin{gathered} w(p) = w(\bot) = 1, \quad w(A \wedge B) = w(A) + w(B) + 2, \\ w(A \vee B) = w(A) + w(B) + 1, \quad w(A \to B) = w(A) + w(B) + 1. \end{gathered} $$
$M$ と $N$ を 2 つの有限の数値の多重集合とする。 $N$ が $M$ から少なくとも 1 つの要素を削除し、削除された要素ごとにそれより小さい有限個の要素を追加することによって得られる場合、$N \prec M$ と書きます。後続の $\Gamma \Rightarrow C$ の *重み* は、$\Gamma$ と $C$ の式の重みのマルチセットです。

::: theorem thm:cutel-g4ip-terminates (G4ipが終了する)
G4ip のどのルールでも、$\prec$ では各前提の重みが結論の重みよりも小さくなります。したがって、G4ip の導出のすべてのブランチ、およびその導出の検索のすべてのブランチは有限であり、G4ip でのシーケンスの導出の検索は停止します。
:::

::: proof
ルールごとに、前提条件が失う式と得られる式に名前を付け、それぞれの利益が損失よりも軽いことを確認します。

正しいルールは $C$ を失い、その部分を獲得し、$\mathrm{L}{\wedge}$ と $\mathrm{L}{\vee}$ は主公式を失い、その部分を獲得します。どの部分も全体よりも軽い。ルール $\mathrm{L}0{\to}$ は $p \to E$ を失い、$E$ を獲得します。ルール $\mathrm{L}{\wedge}{\to}$ は、ウェイト $w(A) + w(B) + w(E) + 3$ の $(A \wedge B) \to E$ を失い、ウェイト $w(A) + w(B) + w(E) + 2$ の $A \to (B \to E)$ を獲得します。これは、$\wedge$の重量の$2$が必要な場所です。ルール $\mathrm{L}{\vee}{\to}$ は、重量 $w(A) + w(B) + w(E) + 2$ の $(A \vee B) \to E$ を失い、それぞれ軽い $A \to E$ と $B \to E$ を獲得します。 $\mathrm{L}{\to}{\to}$ の左側の前提では、重量 $w(A) + w(B) + w(E) + 2$ と $C$ の $(A \to B) \to E$ が減り、それぞれ $(A \to B) \to E$ より軽い $B \to E$ と $A \to B$ が増えます。正しい前提は、$(A \to B) \to E$ を失い、$E$ を獲得します。

関係 $\prec$ は、シーケンスの重みに基づいて十分に根拠があります。各ゲインは損失よりも軽いため、後続の $S$ からの検索のすべての重みは、最大でも $S$ の最大の重み $n$ になります。 $\{1, \ldots, n\}$ 内の数値のマルチセット $M$ をベクトル $(c_n, c_{n-1}, \ldots, c_1)$ にマップします。ここで、$c_k$ は、$M$ 内の $k$ のコピーの数です。 $N \prec M$ および $k$ が削除された最大の要素である場合、$N$ には $M$ よりも $k$ のコピーが少なく、より大きな各要素の数は同じになります。したがって、$N$ のベクトルは辞書順に小さくなります。 $n$ 自然数のベクトルの辞書編集順序には、$n$ での帰納法により、無限の降順連鎖がありません。このようなチェーンでは、最初のエントリが上昇することはなく、ある時点からは同じままになります。その時点から、他のエントリは、$n - 1$ 数値のベクトルの無限下降チェーンを形成します。したがって、ブランチには重みの無限下降チェーンはありません。

後続の検索ツリーは有限に分岐します。各ノードには、試すべき有限の数のルールと主公式があります。各分岐は有限であるため、ケーニッヒの補題 (@thm:psc-konig) によりツリーは有限となり、検索は停止します。
:::

::: lean thm:cutel-g4ip-terminates
:::

::: proposition prop:cutel-g4ip-equivalent (G4ip and LJ) {lean="none: the proof of the equivalence of G4ip and LJ by the method of Dyckhoff is long"}
シークエントは、LJ で導出可能な場合に限り、G4ip で導出可能です。
:::

::: proof
シーケンスが G4ip で導出可能であれば、LJ のルールではない G4ip の各ルールを LJ + Cut の導出の一部に置き換えます。ルール $\mathrm{L}0{\to}$ は、公理 $\Gamma, p, p \to E \Rightarrow p$ を左の前提とした $\mathrm{L}{\to}$ です。他の 3 つのそれぞれについて、LJ は主公式から新しい公式を導き出し、それぞれの新しい公式をカットすることで、主公式によって弱められた G4ip の前提が導入されます。たとえば、$\mathrm{L}{\to}{\to}$ の場合、$B$ から $A \to B$ が得られるため、LJ は $\Gamma, (A \to B) \to E \Rightarrow B \to E$ を導き出します。左の前提で $B \to E$ をカットすると $\Gamma, (A \to B) \to E \Rightarrow A \to B$ が得られ、右の前提で $\mathrm{L}{\to}$ で結論が得られます。次に、@thm:cutel-hauptsatz がカットを削除します。

逆は [@dyckhoff1992] の主定理ですが、ここでは証明しません。 @exr:cutel-dyckhoff1992 は、より単純な救済策、左の前提が $A \to B$ を削除するルール $\mathrm{L}{\to}$ が導出可能なシーケンスを失う理由と、G4ip がそれらをどのように保持するかを示します。
:::

関数 `ToLJ` が証明の前半で、その後 `Eliminate` が LJ で導出します。後半では、証明ではなく証拠を示します。テスト `TestG4ip` は、原子 $p$、$q$、および $r$ の $3000$ ランダム式を受け取ります。 G4ip の証明者は、そのうち $674$ を導き出します。他の $2326$ のそれぞれについて、第 3 章のプログラムは最大 5 つの世界を持つクリプキの対抗モデルを見つけるため、健全性 (@prop:cuho-kripke-sound) によって LJ もそれを導出しません。このテストでは、$674$ の派生のそれぞれをチェックし、それを LJ に変換し、カットを削除して、用語のタイプとして式が含まれていることもチェックします。

## 証明者

証明者は、作業を節約する順序でルールを試行します。検索では、反転可能なルール (@sec:cutel-structural) を適用でき、決して後戻りすることはできません。 G4ip では、$\mathrm{R}{\vee}_1$、$\mathrm{R}{\vee}_2$、$\mathrm{L}{\to}{\to}$ を除くすべてのルールは反転可能であり、$\mathrm{L}{\to}{\to}$ の正しい前提は、その結論が [@dyckhoff1992] であるときはいつでも導出可能です。したがって、これら 3 つのルールだけを 2 回試す必要があります。

::: algorithm alg:cutel-g4ip (Search in G4ip) {lean="none: the search needs the list of all premises of each rule on a multiset, which is long to write in Lean"}
入力: 連続した $\Gamma \Rightarrow C$。出力: G4ip の派生、または検索が失敗したブランチ。

1. $C$ が $\Gamma$ 内のアトムである場合、または $\bot$ が $\Gamma$ 内のアトムである場合は、公理または $\mathrm{L}{\bot}$ を返します。
2. $\Gamma$ に、$\mathrm{L}{\wedge}$、$\mathrm{L}{\vee}$、$\mathrm{L}0{\to}$、$\mathrm{L}{\wedge}{\to}$、または $\mathrm{L}{\vee}{\to}$ が適用される式がある場合、それを最初のそのような式に適用し、その前提を検索し、結果を返します。
3. $C$ が $A \wedge B$ または $A \to B$ の場合、$\mathrm{R}{\wedge}$ または $\mathrm{R}{\to}$ を適用してその敷地を検索します。
4. $C$ が $A \vee B$ の場合、$\Gamma \Rightarrow A$ を検索してから $\Gamma \Rightarrow B$ を検索し、見つかった最初の導出を返します。
5. $\Gamma$ の各 $(A \to B) \to E$ について、$\mathrm{L}{\to}{\to}$ の 2 つの前提を検索し、見つかった最初の導出を返します。
6. 最初に失敗したブランチを含む失敗を返します。
:::

@thm:cutel-g4ip-terminates までに、再帰は停止します。プログラムは試行するシーケンスをカウントします。ここでは、関数 `Prove` のステップ 2 ～ 5 を示します。ここで、`step` はルールの前提条件を順番に検索し、`try` は最初に失敗したブランチを保持します。

```go file=examples/F7/seq/g4ip.go region=cutel-g4ip
for _, m := range g {
    rest := without(g, m)
    switch {
    case m.Kind == cuho.And:
        return step(LAnd, m, Sequent{with(rest, m.A, m.B), c})
    case m.Kind == cuho.Or:
        return step(LOr, m, Sequent{with(rest, m.A), c}, Sequent{with(rest, m.B), c})
    case m.Kind != cuho.Imp:
    case m.A.Kind == cuho.Atom && index(rest, m.A) >= 0:
        return step(L0Imp, m, Sequent{with(rest, m.B), c})
    case m.A.Kind == cuho.And:
        return step(LAndImp, m, Sequent{with(rest, cuho.Im(m.A.A, cuho.Im(m.A.B, m.B))), c})
    case m.A.Kind == cuho.Or:
        return step(LOrImp, m, Sequent{with(rest, cuho.Im(m.A.A, m.B), cuho.Im(m.A.B, m.B)), c})
    }
}
switch c.Kind {
case cuho.And:
    return step(RAnd, nil, Sequent{g, c.A}, Sequent{g, c.B})
case cuho.Imp:
    return step(RImp, nil, Sequent{with(g, c.A), c.B})
}
var first []Sequent
try := func(d *Deriv, f []Sequent) *Deriv {
    if d == nil && first == nil {
        first = f
    }
    return d
}
if c.Kind == cuho.Or {
    if d := try(step(ROr1, nil, Sequent{g, c.A})); d != nil {
        return d, nil
    }
    if d := try(step(ROr2, nil, Sequent{g, c.B})); d != nil {
        return d, nil
    }
}
for _, m := range g {
    if m.Kind == cuho.Imp && m.A.Kind == cuho.Imp {
        rest := without(g, m)
        p0 := Sequent{with(rest, cuho.Im(m.A.B, m.B)), m.A}
        if d := try(step(LImpImp, m, p0, Sequent{with(rest, m.B), c})); d != nil {
            return d, nil
        }
    }
}
```

パースの続編では、`seq -prove "(p → q) → p ⇒ p"` が印刷されます

```text
no derivation, 3 sequents tried; a failed branch:
0  (p → q) → p ⇒ p
1  q → p ⇒ p → q
2  q → p, p ⇒ q
```

これは @fig:cutel-loop の右半分です。最後のシーケンスでは、$q \to p$ は $q$ を必要としますが、それを与えるものはありません。導出のある式では、`seq -prove "((p → q) → p) → (p → q) → q"` は $8$ シーケンスの後に $8$ ルールの導出を見つけます。

```text
R→   ⇒ ((p → q) → p) → (p → q) → q
  R→   (p → q) → p ⇒ (p → q) → q
    L→→  (p → q) → p, p → q ⇒ q
      R→   p → q, q → p ⇒ p → q
        L0→  p → q, q → p, p ⇒ q
          Ax   q → p, p, q ⇒ q
      L0→  p → q, p ⇒ q
        Ax   p, q ⇒ q
rules 8, sequents tried 8
```

フラグ `-lj` を使用すると、コマンドは続行されます。`ToLJ` は、$16$ ルールと $q \to p$ の 1 つのカットを使用して LJ で導出を行い、`Eliminate` (@alg:cutel-eliminate) はカットを削除し、$10$ ルールを残します。このカットフリーの導出から、`ToTerm` (@sec:cutel-translation) という用語が読み取られます。
$$ \lambda x_1{:}(p \to q) \to p.\,\lambda x_2{:}p \to q.\,x_2\,(x_1\,(\lambda x_3{:}p.\,x_2\,x_3)). $$

コマンド `seq -twenty` は、第 3 章の 20 の式に対して証明者を実行し、試行するシーケンスの数とそこに住む住民を検索するノードの数 (@alg:cuho-inhabit) を比較します。

```text
1  p → p                                    G4ip true     2 sequents   search    2 nodes
2  p → q → p                                G4ip true     3 sequents   search    3 nodes
3  (p → q → r) → (p → q) → p → r            G4ip true     7 sequents   search    7 nodes
4  (p → q) → (q → r) → p → r                G4ip true     6 sequents   search    6 nodes
5  ((p → q) → p) → p                        G4ip false    4 sequents   search    4 nodes
6  ¬¬p → p                                  G4ip false    4 sequents   search    6 nodes
7  p → ¬¬p                                  G4ip true     4 sequents   search    5 nodes
8  ¬¬¬p → ¬p                                G4ip true     7 sequents   search    7 nodes
9  (p → q) → ¬q → ¬p                        G4ip true     6 sequents   search    7 nodes
10 (¬q → ¬p) → p → q                        G4ip false    5 sequents   search    7 nodes
11 p ∧ q → q ∧ p                            G4ip true     5 sequents   search    4 nodes
12 (p → q ∧ r) → (p → q) ∧ (p → r)          G4ip true    10 sequents   search    8 nodes
13 (p ∧ q → r) → p → q → r                  G4ip true     7 sequents   search    7 nodes
14 (p → q → r) → p ∧ q → r                  G4ip true     6 sequents   search    5 nodes
15 ¬(p ∧ ¬p)                                G4ip true     4 sequents   search    3 nodes
16 ¬¬(¬¬p → p)                              G4ip true     9 sequents   search   12 nodes
17 (¬¬p → ¬¬q) → ¬¬(p → q)                  G4ip true    17 sequents   search   15 nodes
18 ((p → q) → r) → q → r                    G4ip true     7 sequents   search    5 nodes
19 (¬p → p) → p                             G4ip false    4 sequents   search    4 nodes
20 ((p → q) → q) → (q → p) → p              G4ip false    5 sequents   search    8 nodes
```

2 つの手順はすべての式で一致しており、これらの小さな入力に関してはコストが近いです。第 3 章の検索では、停止するために繰り返しのゴールをチェックする必要がありますが、$\vee$ は処理されません。 G4ip の証明者はチェックも束縛も必要とせず、すべての接続詞を処理します。

## Leanのそれ

Lean 用の数学ライブラリである Mathlib には、直観主義的な命題論理の決定手順である `itauto` という戦術があります。そのドキュメントには、G4ip を実装していると記載されており、[@dyckhoff1992] が引用されています。これは証明項を返しますが、その項は公理を使用していないため、第 3 章の意味での直観的な証明です。Mathlib の戦術 `tauto` は古典的なトートロジーを証明し、選択した公理を使用します。以下のファイルは Lean 4 と Mathlib でチェックされました。

```lean
import Mathlib.Tactic.Tauto
import Mathlib.Tactic.ITauto

theorem g4ipTerm (A B : Prop) : ((A → B) → A) → (A → B) → B :=
  fun x1 x2 => x2 (x1 (fun x3 => x2 x3))
#print axioms g4ipTerm  -- does not depend on any axioms

theorem byITauto (A B : Prop) : ((A → B) → A) → (A → B) → B := by itauto
#print axioms byITauto  -- does not depend on any axioms

theorem byTauto (A B : Prop) : ((A → B) → A) → (A → B) → B := by tauto
#print axioms byTauto  -- [propext, Classical.choice, Quot.sound]

theorem nnem (A : Prop) : ¬¬(A ∨ ¬A) := by itauto
#print axioms nnem  -- does not depend on any axioms
```

最初の定理は、プログラムが見つけた、Leanで書かれた用語です。パースの法則 $((A \to B) \to A) \to A$ では、`itauto` はメッセージ `itauto failed` とゴール `h0 : (A → B) → A ⊢ A` で失敗し、G4ip の検索は失敗しますが、`tauto` は古典的な公理でそれを証明します。

::: check chk:cutel-g4ip
1. G4ip のどのルールが $(p \wedge q) \to r, p, q \Rightarrow r$ に適用されますか?またその前提は何ですか?
2. $(p \vee q) \to r$ と、その代わりに $\mathrm{L}{\vee}{\to}$ が配置する式の重みを計算します。
3. G4ip での検索がブランチ上で同じシーケンスに 2 回遭遇しないのはなぜですか?
:::
